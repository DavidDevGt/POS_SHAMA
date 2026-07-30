package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pos-shama/internal/domain"
)

type CotizacionRepo struct {
	pool *pgxpool.Pool
}

func NewCotizacionRepo(pool *pgxpool.Pool) *CotizacionRepo {
	return &CotizacionRepo{pool: pool}
}

func (r *CotizacionRepo) Crear(ctx context.Context, c *domain.Cotizacion) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `
		INSERT INTO cotizacion (id, negocio_id, cliente_id, estado, fecha_expiracion, creada_por, creada_en, venta_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		c.ID, c.NegocioID, c.ClienteID, c.Estado, c.FechaExpiracion, c.CreadaPor, c.CreadaEn, c.VentaID)
	if err != nil {
		return fmt.Errorf("insertar cotización: %w", err)
	}
	for _, it := range c.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO cotizacion_item (id, cotizacion_id, producto_id, descripcion, cantidad, precio_unitario_cent)
			VALUES ($1,$2,$3,$4,$5,$6)`,
			it.ID, c.ID, it.ProductoID, it.Descripcion, it.Cantidad, it.PrecioUnitario)
		if err != nil {
			return fmt.Errorf("insertar ítem de cotización: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func (r *CotizacionRepo) PorID(ctx context.Context, negocioID, id uuid.UUID) (*domain.Cotizacion, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, negocio_id, cliente_id, estado, fecha_expiracion, creada_por, creada_en, venta_id
		FROM cotizacion WHERE negocio_id = $1 AND id = $2`, negocioID, id)

	var c domain.Cotizacion
	err := row.Scan(&c.ID, &c.NegocioID, &c.ClienteID, &c.Estado, &c.FechaExpiracion,
		&c.CreadaPor, &c.CreadaEn, &c.VentaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	if err := r.cargarItems(ctx, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// Listar devuelve las cotizaciones del negocio, más recientes primero, con
// sus ítems cargados. Scoping estricto por negocio_id (multi-tenant).
func (r *CotizacionRepo) Listar(ctx context.Context, negocioID uuid.UUID) ([]domain.Cotizacion, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, negocio_id, cliente_id, estado, fecha_expiracion, creada_por, creada_en, venta_id
		FROM cotizacion WHERE negocio_id = $1 ORDER BY creada_en DESC`, negocioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Cotizacion
	for rows.Next() {
		var c domain.Cotizacion
		if err := rows.Scan(&c.ID, &c.NegocioID, &c.ClienteID, &c.Estado, &c.FechaExpiracion,
			&c.CreadaPor, &c.CreadaEn, &c.VentaID); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := r.cargarItems(ctx, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *CotizacionRepo) cargarItems(ctx context.Context, c *domain.Cotizacion) error {
	rows, err := r.pool.Query(ctx, `
		SELECT id, producto_id, descripcion, cantidad, precio_unitario_cent
		FROM cotizacion_item WHERE cotizacion_id = $1`, c.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var it domain.CotizacionItem
		if err := rows.Scan(&it.ID, &it.ProductoID, &it.Descripcion, &it.Cantidad, &it.PrecioUnitario); err != nil {
			return err
		}
		c.Items = append(c.Items, it)
	}
	return rows.Err()
}

// Guardar persiste transiciones de estado. Los ítems son inmutables después
// de crear (la cotización es un registro histórico, ADR-0004) — solo se
// actualizan estado y venta_id.
func (r *CotizacionRepo) Guardar(ctx context.Context, c *domain.Cotizacion) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE cotizacion SET estado = $3, venta_id = $4 WHERE negocio_id = $1 AND id = $2`,
		c.NegocioID, c.ID, c.Estado, c.VentaID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNoEncontrado
	}
	return nil
}
