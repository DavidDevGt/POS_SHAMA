// Package storagetest provee dobles de prueba en memoria para las
// interfaces de internal/storage. Se usan en tests de internal/app,
// internal/httpapi e internal/worker — nunca en código de producción.
//
// No repiten la lógica transaccional real de Postgres (eso lo cubren los
// tests de integración en internal/storage/postgres); solo satisfacen el
// contrato de las interfaces para poder probar la orquestación de casos de
// uso de forma rápida y determinista. La excepción es VentaRepo: opcionalmente
// refleja el descuento de stock por ítem (ADR-0012) contra un ProductoRepo
// enlazado, porque esa invariante es central para lo que se está probando.
package storagetest

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/google/uuid"
	"pos-shama/internal/domain"
	"pos-shama/internal/storage"
)

// ProductoRepo -------------------------------------------------------------

type ProductoRepo struct {
	mu sync.Mutex
	m  map[uuid.UUID]domain.Producto
}

func NewProductoRepo(seed ...domain.Producto) *ProductoRepo {
	r := &ProductoRepo{m: make(map[uuid.UUID]domain.Producto)}
	for _, p := range seed {
		r.m[p.ID] = p
	}
	return r
}

func (r *ProductoRepo) Crear(_ context.Context, p *domain.Producto) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[p.ID] = *p
	return nil
}

func (r *ProductoRepo) PorID(_ context.Context, negocioID, id uuid.UUID) (*domain.Producto, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.m[id]
	if !ok || p.NegocioID != negocioID {
		return nil, domain.ErrNoEncontrado
	}
	cp := p
	return &cp, nil
}

func (r *ProductoRepo) Listar(_ context.Context, negocioID uuid.UUID) ([]domain.Producto, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Producto
	for _, p := range r.m {
		if p.NegocioID == negocioID && p.Activo {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *ProductoRepo) Actualizar(_ context.Context, p *domain.Producto) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.m[p.ID]; !ok {
		return domain.ErrNoEncontrado
	}
	r.m[p.ID] = *p
	return nil
}

// descontar refleja, en memoria, el mismo descuento atómico por ítem que
// hace Postgres — usado por VentaRepo cuando está enlazado a un ProductoRepo.
func (r *ProductoRepo) descontar(negocioID, productoID uuid.UUID, cantidad int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.m[productoID]
	if !ok || p.NegocioID != negocioID {
		return domain.ErrNoEncontrado
	}
	if p.Stock < cantidad {
		return fmt.Errorf("%w: %q (disponible %d, solicitado %d)",
			domain.ErrStockInsuficiente, p.Nombre, p.Stock, cantidad)
	}
	p.Stock -= cantidad
	r.m[productoID] = p
	return nil
}

// Stock expone el stock actual para aserciones en los tests.
func (r *ProductoRepo) Stock(productoID uuid.UUID) int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.m[productoID].Stock
}

// ClienteRepo -------------------------------------------------------------

type ClienteRepo struct {
	mu sync.Mutex
	m  map[uuid.UUID]domain.Cliente
}

func NewClienteRepo(seed ...domain.Cliente) *ClienteRepo {
	r := &ClienteRepo{m: make(map[uuid.UUID]domain.Cliente)}
	for _, c := range seed {
		r.m[c.ID] = c
	}
	return r
}

func (r *ClienteRepo) Crear(_ context.Context, c *domain.Cliente) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c.NIT == "" {
		c.NIT = "CF" // misma normalización que Postgres, sobre el puntero recibido
	}
	r.m[c.ID] = *c
	return nil
}

func (r *ClienteRepo) PorID(_ context.Context, negocioID, id uuid.UUID) (*domain.Cliente, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.m[id]
	if !ok || c.NegocioID != negocioID {
		return nil, domain.ErrNoEncontrado
	}
	cp := c
	return &cp, nil
}

func (r *ClienteRepo) Listar(_ context.Context, negocioID uuid.UUID) ([]domain.Cliente, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Cliente
	for _, c := range r.m {
		if c.NegocioID == negocioID {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nombre < out[j].Nombre })
	return out, nil
}

// CotizacionRepo -------------------------------------------------------------

type CotizacionRepo struct {
	mu   sync.Mutex
	byID map[uuid.UUID]domain.Cotizacion
}

func NewCotizacionRepo() *CotizacionRepo {
	return &CotizacionRepo{byID: make(map[uuid.UUID]domain.Cotizacion)}
}

func (r *CotizacionRepo) Crear(_ context.Context, c *domain.Cotizacion) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[c.ID] = *c
	return nil
}

func (r *CotizacionRepo) PorID(_ context.Context, negocioID, id uuid.UUID) (*domain.Cotizacion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.byID[id]
	if !ok || c.NegocioID != negocioID {
		return nil, domain.ErrNoEncontrado
	}
	cp := c
	cp.Items = append([]domain.CotizacionItem(nil), c.Items...)
	return &cp, nil
}

func (r *CotizacionRepo) Guardar(_ context.Context, c *domain.Cotizacion) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byID[c.ID]; !ok {
		return domain.ErrNoEncontrado
	}
	r.byID[c.ID] = *c
	return nil
}

func (r *CotizacionRepo) Listar(_ context.Context, negocioID uuid.UUID) ([]domain.Cotizacion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Cotizacion
	for _, c := range r.byID {
		if c.NegocioID != negocioID {
			continue
		}
		cp := c
		cp.Items = append([]domain.CotizacionItem(nil), c.Items...)
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreadaEn.After(out[j].CreadaEn) })
	return out, nil
}

// VentaRepo -------------------------------------------------------------

type VentaRepo struct {
	mu   sync.Mutex
	byID map[uuid.UUID]domain.Venta
	dtes map[uuid.UUID]domain.DTE

	// Productos, si se setea, hace que Crear/EntregarItem descuenten stock
	// de verdad (igual que Postgres) en vez de solo aceptar cualquier cosa.
	Productos *ProductoRepo

	// Hooks de error para forzar escenarios puntuales sin duplicar el tipo
	// del fake — mismo patrón que fel/mock.Certificador.FallarSiguiente.
	ErrCrear        error
	ErrEntregarItem error
}

func NewVentaRepo() *VentaRepo {
	return &VentaRepo{byID: make(map[uuid.UUID]domain.Venta), dtes: make(map[uuid.UUID]domain.DTE)}
}

func (r *VentaRepo) Crear(_ context.Context, v *domain.Venta) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ErrCrear != nil {
		return r.ErrCrear
	}
	if r.Productos != nil {
		for _, it := range v.Items {
			if it.EstadoEntrega != domain.EntregaInmediata {
				continue // bajo pedido: no se descuenta ahora (ADR-0012)
			}
			if err := r.Productos.descontar(v.NegocioID, it.ProductoID, it.Cantidad); err != nil {
				return err
			}
		}
	}
	cp := *v
	cp.Items = append([]domain.VentaItem(nil), v.Items...)
	cp.Pagos = append([]domain.Pago(nil), v.Pagos...)
	r.byID[v.ID] = cp
	return nil
}

func (r *VentaRepo) PorID(_ context.Context, negocioID, id uuid.UUID) (*domain.Venta, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.byID[id]
	if !ok || v.NegocioID != negocioID {
		return nil, domain.ErrNoEncontrado
	}
	cp := v
	cp.Items = append([]domain.VentaItem(nil), v.Items...)
	cp.Pagos = append([]domain.Pago(nil), v.Pagos...)
	return &cp, nil
}

func (r *VentaRepo) PendientesCertificacion(_ context.Context, limite int) ([]domain.Venta, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Venta
	for _, v := range r.byID {
		if v.EstadoCertificacion == domain.CertificacionPendiente {
			out = append(out, v)
			if len(out) >= limite {
				break
			}
		}
	}
	return out, nil
}

func (r *VentaRepo) MarcarCertificada(_ context.Context, ventaID uuid.UUID, dte *domain.DTE) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.byID[ventaID]
	if !ok {
		return domain.ErrNoEncontrado
	}
	v.EstadoCertificacion = domain.CertificacionEmitida
	r.byID[ventaID] = v
	r.dtes[ventaID] = *dte
	return nil
}

func (r *VentaRepo) MarcarErrorCertificacion(_ context.Context, ventaID uuid.UUID, motivo string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.byID[ventaID]
	if !ok {
		return domain.ErrNoEncontrado
	}
	v.EstadoCertificacion = domain.CertificacionError
	r.byID[ventaID] = v
	return nil
}

func (r *VentaRepo) RegistrarPago(_ context.Context, p *domain.Pago) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.byID[p.VentaID]
	if !ok {
		return domain.ErrNoEncontrado
	}
	v.Pagos = append(v.Pagos, *p)
	r.byID[p.VentaID] = v
	return nil
}

func (r *VentaRepo) EntregarItem(_ context.Context, negocioID, ventaID, itemID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ErrEntregarItem != nil {
		return r.ErrEntregarItem
	}
	v, ok := r.byID[ventaID]
	if !ok || v.NegocioID != negocioID {
		return domain.ErrNoEncontrado
	}
	for i, it := range v.Items {
		if it.ID != itemID {
			continue
		}
		if it.EstadoEntrega != domain.EntregaPendiente {
			return domain.ErrItemNoPendiente
		}
		if r.Productos != nil {
			if err := r.Productos.descontar(negocioID, it.ProductoID, it.Cantidad); err != nil {
				return err
			}
		}
		v.Items[i].EstadoEntrega = domain.EntregaInmediata
		r.byID[ventaID] = v
		return nil
	}
	return domain.ErrNoEncontrado
}

func (r *VentaRepo) ItemsPendientes(_ context.Context, negocioID uuid.UUID) ([]storage.ItemPendiente, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []storage.ItemPendiente
	for _, v := range r.byID {
		if v.NegocioID != negocioID {
			continue
		}
		for _, it := range v.Items {
			if it.EstadoEntrega != domain.EntregaPendiente {
				continue
			}
			out = append(out, storage.ItemPendiente{
				VentaID: v.ID, ItemID: it.ID, ProductoID: it.ProductoID,
				ClienteID: v.ClienteID, Descripcion: it.Descripcion,
				Cantidad: it.Cantidad, CreadaEn: v.CreadaEn,
			})
		}
	}
	return out, nil
}

func (r *VentaRepo) Listar(_ context.Context, negocioID uuid.UUID) ([]storage.VentaResumen, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []storage.VentaResumen
	for _, v := range r.byID {
		if v.NegocioID != negocioID {
			continue
		}
		vc := v // los derivados se calculan sobre el dominio, como en Postgres (ADR-0010)
		out = append(out, storage.VentaResumen{
			ID:                  vc.ID,
			ClienteID:           vc.ClienteID,
			EsCredito:           vc.EsCredito,
			EstadoCertificacion: vc.EstadoCertificacion,
			TotalCent:           vc.Total(),
			SaldoPendienteCent:  vc.SaldoPendiente(),
			TienePendientes:     vc.TienePendientes(),
			CreadaEn:            vc.CreadaEn,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreadaEn.After(out[j].CreadaEn) })
	return out, nil
}

// DTE expone, para aserciones, el DTE emitido para una venta (o false si no
// se ha emitido).
func (r *VentaRepo) DTE(ventaID uuid.UUID) (domain.DTE, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.dtes[ventaID]
	return d, ok
}

// NegocioRepo -------------------------------------------------------------

type NegocioRepo struct {
	mu sync.Mutex
	m  map[uuid.UUID]domain.ConfiguracionFiscal
}

func NewNegocioRepo(seed ...domain.ConfiguracionFiscal) *NegocioRepo {
	r := &NegocioRepo{m: make(map[uuid.UUID]domain.ConfiguracionFiscal)}
	for _, cf := range seed {
		r.m[cf.NegocioID] = cf
	}
	return r
}

func (r *NegocioRepo) ConfiguracionFiscal(_ context.Context, negocioID uuid.UUID) (*domain.ConfiguracionFiscal, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cf, ok := r.m[negocioID]
	if !ok {
		return nil, domain.ErrNoEncontrado
	}
	cp := cf
	return &cp, nil
}

// Set permite cambiar el régimen configurado en medio de un test — simula
// el caso borde de cambio de régimen entre la venta y su certificación
// (ADR-0009/ADR-0011).
func (r *NegocioRepo) Set(cf domain.ConfiguracionFiscal) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[cf.NegocioID] = cf
}

var (
	_ storage.ProductoRepo   = (*ProductoRepo)(nil)
	_ storage.ClienteRepo    = (*ClienteRepo)(nil)
	_ storage.CotizacionRepo = (*CotizacionRepo)(nil)
	_ storage.VentaRepo      = (*VentaRepo)(nil)
	_ storage.NegocioRepo    = (*NegocioRepo)(nil)
)
