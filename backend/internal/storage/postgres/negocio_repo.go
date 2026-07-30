package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pos-shama/internal/domain"
)

type NegocioRepo struct {
	pool *pgxpool.Pool
}

func NewNegocioRepo(pool *pgxpool.Pool) *NegocioRepo {
	return &NegocioRepo{pool: pool}
}

func (r *NegocioRepo) ConfiguracionFiscal(ctx context.Context, negocioID uuid.UUID) (*domain.ConfiguracionFiscal, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT negocio_id, nit, regimen, certificador
		FROM configuracion_fiscal WHERE negocio_id = $1`, negocioID)

	var c domain.ConfiguracionFiscal
	err := row.Scan(&c.NegocioID, &c.NIT, &c.Regimen, &c.Certificador)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}
