package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pos-shama/internal/domain"
)

type ProductoRepo struct {
	pool *pgxpool.Pool
}

func NewProductoRepo(pool *pgxpool.Pool) *ProductoRepo {
	return &ProductoRepo{pool: pool}
}

func (r *ProductoRepo) Crear(ctx context.Context, p *domain.Producto) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO producto (id, negocio_id, nombre, descripcion, categoria,
		                      precio_venta_cent, costo_cent, stock, activo, creado_en, actualizado_en)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$10)`,
		p.ID, p.NegocioID, p.Nombre, p.Descripcion, p.Categoria,
		p.PrecioVenta, p.Costo, p.Stock, p.Activo, p.CreadoEn)
	return err
}

func (r *ProductoRepo) PorID(ctx context.Context, negocioID, id uuid.UUID) (*domain.Producto, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, negocio_id, nombre, descripcion, categoria,
		       precio_venta_cent, costo_cent, stock, activo, creado_en, actualizado_en
		FROM producto WHERE negocio_id = $1 AND id = $2`, negocioID, id)

	var p domain.Producto
	err := row.Scan(&p.ID, &p.NegocioID, &p.Nombre, &p.Descripcion, &p.Categoria,
		&p.PrecioVenta, &p.Costo, &p.Stock, &p.Activo, &p.CreadoEn, &p.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductoRepo) Listar(ctx context.Context, negocioID uuid.UUID) ([]domain.Producto, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, negocio_id, nombre, descripcion, categoria,
		       precio_venta_cent, costo_cent, stock, activo, creado_en, actualizado_en
		FROM producto WHERE negocio_id = $1 AND activo ORDER BY nombre`, negocioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Producto
	for rows.Next() {
		var p domain.Producto
		if err := rows.Scan(&p.ID, &p.NegocioID, &p.Nombre, &p.Descripcion, &p.Categoria,
			&p.PrecioVenta, &p.Costo, &p.Stock, &p.Activo, &p.CreadoEn, &p.ActualizadoEn); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *ProductoRepo) Actualizar(ctx context.Context, p *domain.Producto) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE producto
		SET nombre=$3, descripcion=$4, categoria=$5, precio_venta_cent=$6,
		    costo_cent=$7, stock=$8, activo=$9, actualizado_en=now()
		WHERE negocio_id=$1 AND id=$2`,
		p.NegocioID, p.ID, p.Nombre, p.Descripcion, p.Categoria,
		p.PrecioVenta, p.Costo, p.Stock, p.Activo)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNoEncontrado
	}
	return nil
}
