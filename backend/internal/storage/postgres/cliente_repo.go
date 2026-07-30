package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pos-shama/internal/domain"
)

type ClienteRepo struct {
	pool *pgxpool.Pool
}

func NewClienteRepo(pool *pgxpool.Pool) *ClienteRepo {
	return &ClienteRepo{pool: pool}
}

// Crear persiste un cliente. Si no trae NIT se asume "CF" (consumidor final):
// se normaliza sobre el puntero recibido para que quien llamó vea el valor
// efectivo (el mismo que quedó en la base), no un campo vacío.
func (r *ClienteRepo) Crear(ctx context.Context, c *domain.Cliente) error {
	if c.NIT == "" {
		c.NIT = "CF"
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO cliente (id, negocio_id, nombre, telefono, nit, creado_en)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		c.ID, c.NegocioID, c.Nombre, c.Telefono, c.NIT, c.CreadoEn)
	return err
}

// PorID alimenta al worker de certificación (ADR-0011): el NIT real del
// cliente, cuando la venta lo tiene asociado, en vez de "CF" siempre.
func (r *ClienteRepo) PorID(ctx context.Context, negocioID, id uuid.UUID) (*domain.Cliente, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, negocio_id, nombre, telefono, nit, creado_en
		FROM cliente WHERE negocio_id = $1 AND id = $2`, negocioID, id)

	var c domain.Cliente
	err := row.Scan(&c.ID, &c.NegocioID, &c.Nombre, &c.Telefono, &c.NIT, &c.CreadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClienteRepo) Listar(ctx context.Context, negocioID uuid.UUID) ([]domain.Cliente, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, negocio_id, nombre, telefono, nit, creado_en
		FROM cliente WHERE negocio_id = $1 ORDER BY nombre`, negocioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Cliente
	for rows.Next() {
		var c domain.Cliente
		if err := rows.Scan(&c.ID, &c.NegocioID, &c.Nombre, &c.Telefono, &c.NIT, &c.CreadoEn); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
