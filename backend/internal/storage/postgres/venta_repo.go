package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"pos-shama/internal/domain"
	"pos-shama/internal/storage"
)

type VentaRepo struct {
	pool *pgxpool.Pool
}

func NewVentaRepo(pool *pgxpool.Pool) *VentaRepo {
	return &VentaRepo{pool: pool}
}

// Crear persiste la venta, sus ítems y pagos iniciales, y descuenta stock —
// todo en una transacción. El descuento SOLO ocurre para ítems con
// EstadoEntrega == EntregaInmediata: un ítem EntregaPendiente (venta bajo
// pedido, ADR-0012) no toca el inventario hasta que se entrega de verdad
// (VentaRepo.EntregarItem). Si un ítem inmediato no alcanza stock, el CHECK
// de la tabla producto hace fallar el UPDATE y la venta completa se
// revierte: el inventario nunca miente (ADR-0010). La capa de aplicación
// es responsable de decidir de antemano, por ítem, cuál estado corresponde.
func (r *VentaRepo) Crear(ctx context.Context, v *domain.Venta) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `
		INSERT INTO venta (id, negocio_id, cliente_id, cotizacion_origen_id, es_credito,
		                   estado_certificacion, regimen_al_vender, creada_por, creada_en)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		v.ID, v.NegocioID, v.ClienteID, v.CotizacionOrigenID, v.EsCredito,
		v.EstadoCertificacion, v.RegimenAlVender, v.CreadaPor, v.CreadaEn)
	if err != nil {
		return fmt.Errorf("insertar venta: %w", err)
	}

	for _, it := range v.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO venta_item (id, venta_id, producto_id, descripcion, cantidad, precio_unitario_cent, estado_entrega)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			it.ID, v.ID, it.ProductoID, it.Descripcion, it.Cantidad, it.PrecioUnitario, it.EstadoEntrega)
		if err != nil {
			return fmt.Errorf("insertar ítem: %w", err)
		}
		if it.EstadoEntrega != domain.EntregaInmediata {
			continue // bajo pedido: el stock se descuenta al entregar, no ahora
		}
		_, err = tx.Exec(ctx,
			`UPDATE producto SET stock = stock - $3, actualizado_en = now()
			 WHERE negocio_id = $1 AND id = $2`,
			v.NegocioID, it.ProductoID, it.Cantidad)
		if err != nil {
			return fmt.Errorf("descontar stock: %w", err)
		}
	}

	for _, p := range v.Pagos {
		if err := insertarPago(ctx, tx, &p); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// EntregarItem completa un ítem bajo pedido (ADR-0012): descuenta el stock
// del producto (que ya llegó al negocio) y marca el ítem entregado, en una
// sola transacción. Si el producto TODAVÍA no tiene stock suficiente, se
// rechaza con domain.ErrStockInsuficiente — se valida explícitamente en vez
// de dejar que el CHECK de la tabla producto lo haga, para no repetir el
// mismo defecto que originó este ADR (un caso de negocio legítimo saliendo
// como error 500 genérico).
func (r *VentaRepo) EntregarItem(ctx context.Context, negocioID, ventaID, itemID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var productoID uuid.UUID
	var cantidad int64
	var estado domain.EstadoEntregaItem
	err = tx.QueryRow(ctx, `
		SELECT vi.producto_id, vi.cantidad, vi.estado_entrega
		FROM venta_item vi
		JOIN venta v ON v.id = vi.venta_id
		WHERE v.negocio_id = $1 AND vi.venta_id = $2 AND vi.id = $3
		FOR UPDATE OF vi`,
		negocioID, ventaID, itemID,
	).Scan(&productoID, &cantidad, &estado)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("consultar ítem: %w", err)
	}
	if estado != domain.EntregaPendiente {
		return domain.ErrItemNoPendiente
	}

	var nombre string
	var stockActual int64
	err = tx.QueryRow(ctx,
		`SELECT nombre, stock FROM producto WHERE negocio_id = $1 AND id = $2 FOR UPDATE`,
		negocioID, productoID,
	).Scan(&nombre, &stockActual)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("consultar producto: %w", err)
	}
	if stockActual < cantidad {
		return fmt.Errorf("%w: %q (disponible %d, solicitado %d)",
			domain.ErrStockInsuficiente, nombre, stockActual, cantidad)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE producto SET stock = stock - $3, actualizado_en = now()
		 WHERE negocio_id = $1 AND id = $2`,
		negocioID, productoID, cantidad); err != nil {
		return fmt.Errorf("descontar stock: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE venta_item SET estado_entrega = $1 WHERE id = $2`,
		domain.EntregaInmediata, itemID); err != nil {
		return fmt.Errorf("marcar entregado: %w", err)
	}

	return tx.Commit(ctx)
}

// ItemsPendientes alimenta el operativo "qué le debo entregar a quién"
// (ADR-0012): todo ítem bajo pedido que aún no se ha completado.
func (r *VentaRepo) ItemsPendientes(ctx context.Context, negocioID uuid.UUID) ([]storage.ItemPendiente, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT vi.venta_id, vi.id, vi.producto_id, v.cliente_id, vi.descripcion, vi.cantidad, v.creada_en
		FROM venta_item vi
		JOIN venta v ON v.id = vi.venta_id
		WHERE v.negocio_id = $1 AND vi.estado_entrega = $2
		ORDER BY v.creada_en`,
		negocioID, domain.EntregaPendiente)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []storage.ItemPendiente
	for rows.Next() {
		var it storage.ItemPendiente
		if err := rows.Scan(&it.VentaID, &it.ItemID, &it.ProductoID, &it.ClienteID,
			&it.Descripcion, &it.Cantidad, &it.CreadaEn); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// Listar devuelve un resumen de las ventas del negocio, más recientes
// primero. Total, saldo y pendientes se calculan en una sola consulta
// agregada (SUM de ítems y pagos) en vez de cargar el detalle completo de
// cada venta: es un listado de solo lectura. El saldo se deriva aquí igual
// que en el dominio (ADR-0010) — total de ítems menos total pagado. Todo el
// scoping se hace por v.negocio_id; los agregados van por venta_id, que
// pertenece a una sola venta y por tanto a un solo negocio.
func (r *VentaRepo) Listar(ctx context.Context, negocioID uuid.UUID) ([]storage.VentaResumen, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT v.id, v.cliente_id, v.es_credito, v.estado_certificacion,
		       COALESCE(i.total, 0)::BIGINT AS total_cent,
		       (COALESCE(i.total, 0) - COALESCE(p.pagado, 0))::BIGINT AS saldo_cent,
		       COALESCE(i.pendientes, 0) > 0 AS tiene_pendientes,
		       v.creada_en
		FROM venta v
		LEFT JOIN (
			SELECT venta_id,
			       SUM(cantidad * precio_unitario_cent) AS total,
			       COUNT(*) FILTER (WHERE estado_entrega = $2) AS pendientes
			FROM venta_item
			GROUP BY venta_id
		) i ON i.venta_id = v.id
		LEFT JOIN (
			SELECT venta_id, SUM(monto_cent) AS pagado
			FROM pago
			GROUP BY venta_id
		) p ON p.venta_id = v.id
		WHERE v.negocio_id = $1
		ORDER BY v.creada_en DESC`,
		negocioID, domain.EntregaPendiente)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []storage.VentaResumen
	for rows.Next() {
		var vr storage.VentaResumen
		if err := rows.Scan(&vr.ID, &vr.ClienteID, &vr.EsCredito, &vr.EstadoCertificacion,
			&vr.TotalCent, &vr.SaldoPendienteCent, &vr.TienePendientes, &vr.CreadaEn); err != nil {
			return nil, err
		}
		out = append(out, vr)
	}
	return out, rows.Err()
}

func (r *VentaRepo) PorID(ctx context.Context, negocioID, id uuid.UUID) (*domain.Venta, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, negocio_id, cliente_id, cotizacion_origen_id, es_credito,
		       estado_certificacion, regimen_al_vender, creada_por, creada_en
		FROM venta WHERE negocio_id = $1 AND id = $2`, negocioID, id)

	v, err := escanearVenta(row)
	if err != nil {
		return nil, err
	}
	if err := r.cargarDetalle(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

func (r *VentaRepo) PendientesCertificacion(ctx context.Context, limite int) ([]domain.Venta, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, negocio_id, cliente_id, cotizacion_origen_id, es_credito,
		       estado_certificacion, regimen_al_vender, creada_por, creada_en
		FROM venta
		WHERE estado_certificacion = $1
		ORDER BY creada_en
		LIMIT $2`, domain.CertificacionPendiente, limite)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Venta
	for rows.Next() {
		v, err := escanearVenta(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := r.cargarDetalle(ctx, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *VentaRepo) MarcarCertificada(ctx context.Context, ventaID uuid.UUID, dte *domain.DTE) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `
		INSERT INTO dte (id, venta_id, tipo, numero_autorizacion, serie, numero, xml, pdf_url, certificado_en)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		dte.ID, dte.VentaID, dte.Tipo, dte.NumeroAutorizacion, dte.Serie, dte.Numero,
		dte.XML, dte.PDFURL, dte.CertificadoEn)
	if err != nil {
		return fmt.Errorf("insertar dte: %w", err)
	}

	tag, err := tx.Exec(ctx,
		`UPDATE venta SET estado_certificacion = $2, error_certificacion = NULL WHERE id = $1`,
		ventaID, domain.CertificacionEmitida)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNoEncontrado
	}
	return tx.Commit(ctx)
}

func (r *VentaRepo) MarcarErrorCertificacion(ctx context.Context, ventaID uuid.UUID, motivo string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE venta SET estado_certificacion = $2, error_certificacion = $3 WHERE id = $1`,
		ventaID, domain.CertificacionError, motivo)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNoEncontrado
	}
	return nil
}

func (r *VentaRepo) RegistrarPago(ctx context.Context, p *domain.Pago) error {
	return insertarPago(ctx, r.pool, p)
}

// --- helpers ---

// ejecutor lo satisfacen tanto *pgxpool.Pool como pgx.Tx: permite insertar
// pagos dentro de la transacción de la venta o como abono independiente.
type ejecutor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func insertarPago(ctx context.Context, db ejecutor, p *domain.Pago) error {
	_, err := db.Exec(ctx, `
		INSERT INTO pago (id, venta_id, metodo, monto_cent, referencia_pasarela, recibido_por, recibido_en)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		p.ID, p.VentaID, p.Metodo, p.Monto, p.ReferenciaPasarela, p.RecibidoPor, p.RecibidoEn)
	return err
}

func escanearVenta(row pgx.Row) (*domain.Venta, error) {
	var v domain.Venta
	err := row.Scan(&v.ID, &v.NegocioID, &v.ClienteID, &v.CotizacionOrigenID, &v.EsCredito,
		&v.EstadoCertificacion, &v.RegimenAlVender, &v.CreadaPor, &v.CreadaEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNoEncontrado
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *VentaRepo) cargarDetalle(ctx context.Context, v *domain.Venta) error {
	rows, err := r.pool.Query(ctx, `
		SELECT id, producto_id, descripcion, cantidad, precio_unitario_cent, estado_entrega
		FROM venta_item WHERE venta_id = $1`, v.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var it domain.VentaItem
		if err := rows.Scan(&it.ID, &it.ProductoID, &it.Descripcion, &it.Cantidad, &it.PrecioUnitario, &it.EstadoEntrega); err != nil {
			return err
		}
		v.Items = append(v.Items, it)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	prows, err := r.pool.Query(ctx, `
		SELECT id, venta_id, metodo, monto_cent, referencia_pasarela, recibido_por, recibido_en
		FROM pago WHERE venta_id = $1 ORDER BY recibido_en`, v.ID)
	if err != nil {
		return err
	}
	defer prows.Close()
	for prows.Next() {
		var p domain.Pago
		if err := prows.Scan(&p.ID, &p.VentaID, &p.Metodo, &p.Monto, &p.ReferenciaPasarela, &p.RecibidoPor, &p.RecibidoEn); err != nil {
			return err
		}
		v.Pagos = append(v.Pagos, p)
	}
	return prows.Err()
}
