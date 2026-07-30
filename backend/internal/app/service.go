// Package app orquesta los casos de uso: coordina dominio, storage y
// tiempo. Las reglas de negocio viven en domain; aquí solo se coordinan.
package app

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"pos-shama/internal/domain"
	"pos-shama/internal/storage"
)

type Service struct {
	productos    storage.ProductoRepo
	cotizaciones storage.CotizacionRepo
	ventas       storage.VentaRepo
	negocios     storage.NegocioRepo
	ahora        func() time.Time
}

func NewService(
	productos storage.ProductoRepo,
	cotizaciones storage.CotizacionRepo,
	ventas storage.VentaRepo,
	negocios storage.NegocioRepo,
) *Service {
	return &Service{
		productos:    productos,
		cotizaciones: cotizaciones,
		ventas:       ventas,
		negocios:     negocios,
		ahora:        func() time.Time { return time.Now().UTC() },
	}
}

// ItemNuevo es lo mínimo que la UI manda para un ítem: el precio y la
// descripción se toman del catálogo en el servidor — el cliente nunca es
// la autoridad de precios (principio 6 del documento maestro).
type ItemNuevo struct {
	ProductoID uuid.UUID
	Cantidad   int64
}

// resolverItems decide, ítem por ítem, si hay stock para entrega inmediata
// o si corresponde venta bajo pedido (ADR-0012). No es una decisión
// automática silenciosa: si falta stock y el vendedor no autorizó
// PermitirPedido, la operación completa falla con ErrStockInsuficiente —
// igual de explícito que rechazar un pago que excede el saldo (ADR-0010).
func (s *Service) resolverItems(ctx context.Context, negocioID uuid.UUID, items []ItemNuevo, permitirPedido bool) ([]domain.VentaItem, error) {
	out := make([]domain.VentaItem, 0, len(items))
	for _, it := range items {
		p, err := s.productos.PorID(ctx, negocioID, it.ProductoID)
		if err != nil {
			return nil, fmt.Errorf("producto %s: %w", it.ProductoID, err)
		}
		estado := domain.EntregaInmediata
		if p.Stock < it.Cantidad {
			if !permitirPedido {
				return nil, fmt.Errorf("%w: %q (disponible %d, solicitado %d)",
					domain.ErrStockInsuficiente, p.Nombre, p.Stock, it.Cantidad)
			}
			estado = domain.EntregaPendiente
		}
		out = append(out, domain.VentaItem{
			ID:             uuid.New(),
			ProductoID:     p.ID,
			Descripcion:    p.Nombre,
			Cantidad:       it.Cantidad,
			PrecioUnitario: p.PrecioVenta,
			EstadoEntrega:  estado,
		})
	}
	return out, nil
}

type CotizacionNueva struct {
	NegocioID    uuid.UUID
	ClienteID    uuid.UUID
	Items        []ItemNuevo
	DiasVigencia int
	CreadaPor    uuid.UUID
}

func (s *Service) CrearCotizacion(ctx context.Context, in CotizacionNueva) (*domain.Cotizacion, error) {
	if len(in.Items) == 0 {
		return nil, domain.ErrSinItems
	}
	if in.DiasVigencia <= 0 {
		in.DiasVigencia = 7
	}

	c := &domain.Cotizacion{
		ID:              uuid.New(),
		NegocioID:       in.NegocioID,
		ClienteID:       in.ClienteID,
		Estado:          domain.CotizacionDraft,
		FechaExpiracion: s.ahora().AddDate(0, 0, in.DiasVigencia),
		CreadaPor:       in.CreadaPor,
		CreadaEn:        s.ahora(),
	}
	for _, it := range in.Items {
		p, err := s.productos.PorID(ctx, in.NegocioID, it.ProductoID)
		if err != nil {
			return nil, fmt.Errorf("producto %s: %w", it.ProductoID, err)
		}
		c.Items = append(c.Items, domain.CotizacionItem{
			ID:             uuid.New(),
			ProductoID:     p.ID,
			Descripcion:    p.Nombre, // congelada: cambios futuros del catálogo no reescriben lo cotizado
			Cantidad:       it.Cantidad,
			PrecioUnitario: p.PrecioVenta,
		})
	}
	if err := s.cotizaciones.Crear(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// transicionCotizacion aplica una transición de la máquina de estados
// (ADR-0004) y la persiste: cargar → transición de dominio → guardar.
func (s *Service) transicionCotizacion(ctx context.Context, negocioID, cotizacionID uuid.UUID, fn func(*domain.Cotizacion) error) (*domain.Cotizacion, error) {
	c, err := s.cotizaciones.PorID(ctx, negocioID, cotizacionID)
	if err != nil {
		return nil, err
	}
	if err := fn(c); err != nil {
		return nil, err
	}
	if err := s.cotizaciones.Guardar(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) EnviarCotizacion(ctx context.Context, negocioID, cotizacionID uuid.UUID) (*domain.Cotizacion, error) {
	return s.transicionCotizacion(ctx, negocioID, cotizacionID, func(c *domain.Cotizacion) error {
		return c.Enviar(s.ahora())
	})
}

func (s *Service) AceptarCotizacion(ctx context.Context, negocioID, cotizacionID uuid.UUID) (*domain.Cotizacion, error) {
	return s.transicionCotizacion(ctx, negocioID, cotizacionID, func(c *domain.Cotizacion) error {
		return c.Aceptar(s.ahora())
	})
}

// VentaNueva es el flujo de venta rápida (mostrador), sin pasar por una
// cotización previa — el flujo que "paga todo lo demás" según el
// documento maestro.
type VentaNueva struct {
	NegocioID uuid.UUID
	ClienteID *uuid.UUID
	Items     []ItemNuevo
	EsCredito bool
	// PermitirPedido: el vendedor autoriza vender ítems sin stock bajo
	// pedido (ADR-0012). Si es false y falta stock, la venta se rechaza
	// completa con ErrStockInsuficiente en vez de fallar a medias.
	PermitirPedido bool
	CreadaPor      uuid.UUID
}

func (s *Service) CrearVentaDirecta(ctx context.Context, in VentaNueva) (*domain.Venta, error) {
	if len(in.Items) == 0 {
		return nil, domain.ErrSinItems
	}
	cf, err := s.negocios.ConfiguracionFiscal(ctx, in.NegocioID)
	if err != nil {
		return nil, err
	}
	items, err := s.resolverItems(ctx, in.NegocioID, in.Items, in.PermitirPedido)
	if err != nil {
		return nil, err
	}

	v := &domain.Venta{
		ID:                  uuid.New(),
		NegocioID:           in.NegocioID,
		ClienteID:           in.ClienteID,
		Items:               items,
		EsCredito:           in.EsCredito,
		EstadoCertificacion: domain.CertificacionPendiente,
		RegimenAlVender:     cf.Regimen,
		CreadaPor:           in.CreadaPor,
		CreadaEn:            s.ahora(),
	}
	if err := s.ventas.Crear(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

// ConvertirCotizacion cruza la frontera Cotización→Venta (ADR-0004): copia
// ítems, congela el régimen fiscal vigente (ADR-0009/0011), resuelve
// disponibilidad de stock por ítem (ADR-0012) —el stock pudo cambiar entre
// que se cotizó y que se convierte—, persiste la venta y marca la cotización.
func (s *Service) ConvertirCotizacion(ctx context.Context, negocioID, cotizacionID uuid.UUID, esCredito, permitirPedido bool, usuario uuid.UUID) (*domain.Venta, error) {
	c, err := s.cotizaciones.PorID(ctx, negocioID, cotizacionID)
	if err != nil {
		return nil, err
	}
	cf, err := s.negocios.ConfiguracionFiscal(ctx, negocioID)
	if err != nil {
		return nil, err
	}

	v, err := c.ConvertirEnVenta(s.ahora(), esCredito, usuario)
	if err != nil {
		return nil, err
	}
	v.RegimenAlVender = cf.Regimen

	for i := range v.Items {
		p, err := s.productos.PorID(ctx, negocioID, v.Items[i].ProductoID)
		if err != nil {
			return nil, err
		}
		if p.Stock < v.Items[i].Cantidad {
			if !permitirPedido {
				return nil, fmt.Errorf("%w: %q (disponible %d, solicitado %d)",
					domain.ErrStockInsuficiente, p.Nombre, p.Stock, v.Items[i].Cantidad)
			}
			v.Items[i].EstadoEntrega = domain.EntregaPendiente
		}
	}

	if err := s.ventas.Crear(ctx, v); err != nil {
		return nil, err
	}
	if err := s.cotizaciones.Guardar(ctx, c); err != nil {
		// TODO(consistencia): mover conversión completa a una sola
		// transacción de storage cuando se implemente el sync real —
		// hoy una falla aquí deja venta creada y cotización sin marcar.
		return nil, fmt.Errorf("venta creada pero cotización no marcada: %w", err)
	}
	return v, nil
}

// EntregarItemPendiente completa un ítem de venta bajo pedido cuando la
// mercadería llega del proveedor (ADR-0012). El abastecimiento en sí
// (compra a proveedor) queda fuera de alcance del MVP — el stock se ajusta
// hoy vía Producto.Actualizar (PUT /productos/:id) antes de llamar esto.
func (s *Service) EntregarItemPendiente(ctx context.Context, negocioID, ventaID, itemID uuid.UUID) (*domain.Venta, error) {
	if err := s.ventas.EntregarItem(ctx, negocioID, ventaID, itemID); err != nil {
		return nil, err
	}
	return s.ventas.PorID(ctx, negocioID, ventaID)
}

type PagoNuevo struct {
	NegocioID   uuid.UUID
	VentaID     uuid.UUID
	Metodo      domain.MetodoPago
	Monto       domain.Centavos
	Referencia  string
	RecibidoPor uuid.UUID
}

// RegistrarAbono valida contra el saldo derivado (ADR-0010) y persiste.
func (s *Service) RegistrarAbono(ctx context.Context, in PagoNuevo) (*domain.Venta, error) {
	v, err := s.ventas.PorID(ctx, in.NegocioID, in.VentaID)
	if err != nil {
		return nil, err
	}
	p := domain.Pago{
		ID:                 uuid.New(),
		Metodo:             in.Metodo,
		Monto:              in.Monto,
		ReferenciaPasarela: in.Referencia,
		RecibidoPor:        in.RecibidoPor,
		RecibidoEn:         s.ahora(),
	}
	if err := v.RegistrarPago(p); err != nil {
		return nil, err
	}
	// El pago validado es el último de la lista (RegistrarPago le asignó VentaID).
	if err := s.ventas.RegistrarPago(ctx, &v.Pagos[len(v.Pagos)-1]); err != nil {
		return nil, err
	}
	return v, nil
}
