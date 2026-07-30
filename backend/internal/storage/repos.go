// Package storage define los contratos de persistencia del dominio.
// Las implementaciones concretas (postgres) viven en subpaquetes; el
// dominio y los casos de uso dependen solo de estas interfaces.
package storage

import (
	"context"
	"time"

	"github.com/google/uuid"
	"pos-shama/internal/domain"
)

type ProductoRepo interface {
	Crear(ctx context.Context, p *domain.Producto) error
	PorID(ctx context.Context, negocioID, id uuid.UUID) (*domain.Producto, error)
	Listar(ctx context.Context, negocioID uuid.UUID) ([]domain.Producto, error)
	Actualizar(ctx context.Context, p *domain.Producto) error
}

type ClienteRepo interface {
	// Crear persiste un cliente; si NIT viene vacío se asume "CF"
	// (consumidor final) — el repo lo normaliza sobre el puntero recibido.
	Crear(ctx context.Context, c *domain.Cliente) error
	// PorID alimenta, entre otros, al worker de certificación (ADR-0011):
	// necesita el NIT real del cliente para el DTE cuando la venta lo tiene
	// asociado, en vez de asumir siempre consumidor final ("CF").
	PorID(ctx context.Context, negocioID, id uuid.UUID) (*domain.Cliente, error)
	Listar(ctx context.Context, negocioID uuid.UUID) ([]domain.Cliente, error)
}

type CotizacionRepo interface {
	Crear(ctx context.Context, c *domain.Cotizacion) error
	PorID(ctx context.Context, negocioID, id uuid.UUID) (*domain.Cotizacion, error)
	// Guardar persiste transiciones de estado (enviar/aceptar/expirar/convertir).
	Guardar(ctx context.Context, c *domain.Cotizacion) error
	// Listar devuelve las cotizaciones del negocio, más recientes primero.
	Listar(ctx context.Context, negocioID uuid.UUID) ([]domain.Cotizacion, error)
}

type VentaRepo interface {
	// Crear persiste la venta Y descuenta stock en la misma transacción:
	// cruzar la frontera Cotización→Venta es el único evento que toca
	// inventario (ADR-0004), y debe ser atómico.
	Crear(ctx context.Context, v *domain.Venta) error
	PorID(ctx context.Context, negocioID, id uuid.UUID) (*domain.Venta, error)
	// PendientesCertificacion alimenta el worker asíncrono (ADR-0011).
	PendientesCertificacion(ctx context.Context, limite int) ([]domain.Venta, error)
	MarcarCertificada(ctx context.Context, ventaID uuid.UUID, dte *domain.DTE) error
	MarcarErrorCertificacion(ctx context.Context, ventaID uuid.UUID, motivo string) error
	RegistrarPago(ctx context.Context, p *domain.Pago) error

	// EntregarItem completa un ítem de venta bajo pedido (ADR-0012): en una
	// sola transacción descuenta el stock del producto (ahora que llegó) y
	// marca el ítem como entregado. Falla con domain.ErrItemNoPendiente si
	// el ítem no existe en esa venta/negocio o no estaba pendiente.
	EntregarItem(ctx context.Context, negocioID, ventaID, itemID uuid.UUID) error

	// ItemsPendientes alimenta el operativo "qué le debo entregar a quién".
	ItemsPendientes(ctx context.Context, negocioID uuid.UUID) ([]ItemPendiente, error)

	// Listar devuelve un resumen de las ventas del negocio, más recientes
	// primero. Los derivados (total, saldo, pendientes) los calcula la capa
	// de storage — el frontend nunca los recomputa (ADR-0010).
	Listar(ctx context.Context, negocioID uuid.UUID) ([]VentaResumen, error)
}

// VentaResumen es una vista de solo lectura para el listado de ventas: expone
// los derivados que el dominio calcula (total, saldo, pendientes) sin cargar
// ítems ni pagos completos. No es una entidad de dominio.
type VentaResumen struct {
	ID                  uuid.UUID
	ClienteID           *uuid.UUID
	EsCredito           bool
	EstadoCertificacion domain.EstadoCertificacion
	TotalCent           domain.Centavos
	SaldoPendienteCent  domain.Centavos
	TienePendientes     bool
	CreadaEn            time.Time
}

// ItemPendiente es una vista de solo lectura para el reporte operativo de
// ventas bajo pedido — no es una entidad de dominio, solo datos para la UI.
type ItemPendiente struct {
	VentaID     uuid.UUID
	ItemID      uuid.UUID
	ProductoID  uuid.UUID
	ClienteID   *uuid.UUID
	Descripcion string
	Cantidad    int64
	CreadaEn    time.Time
}

type NegocioRepo interface {
	ConfiguracionFiscal(ctx context.Context, negocioID uuid.UUID) (*domain.ConfiguracionFiscal, error)
}
