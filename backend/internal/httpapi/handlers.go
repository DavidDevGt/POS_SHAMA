package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"pos-shama/internal/app"
	"pos-shama/internal/domain"
	"pos-shama/internal/storage"
)

type handlers struct {
	svc          *app.Service
	productos    storage.ProductoRepo
	clientes     storage.ClienteRepo
	cotizaciones storage.CotizacionRepo
	ventas       storage.VentaRepo
}

// responderError traduce errores de dominio a códigos HTTP en un solo lugar.
func responderError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNoEncontrado):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrTransicionInvalida),
		errors.Is(err, domain.ErrCotizacionVencida),
		errors.Is(err, domain.ErrCotizacionYaConvertida),
		errors.Is(err, domain.ErrPagoExcedeSaldo),
		errors.Is(err, domain.ErrStockInsuficiente),
		errors.Is(err, domain.ErrItemNoPendiente):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrSinItems),
		errors.Is(err, domain.ErrMontoInvalido):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno"})
	}
}

// --- Productos ---

type productoReq struct {
	Nombre      string          `json:"nombre" binding:"required"`
	Descripcion string          `json:"descripcion"`
	Categoria   string          `json:"categoria"`
	PrecioVenta domain.Centavos `json:"precio_venta_cent" binding:"required,gt=0"`
	Costo       domain.Centavos `json:"costo_cent" binding:"gte=0"`
	Stock       int64           `json:"stock" binding:"gte=0"`
}

func (h *handlers) listarProductos(c *gin.Context) {
	out, err := h.productos.Listar(c.Request.Context(), negocioID(c))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"productos": out})
}

func (h *handlers) crearProducto(c *gin.Context) {
	var req productoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p := &domain.Producto{
		ID:          uuid.New(),
		NegocioID:   negocioID(c),
		Nombre:      req.Nombre,
		Descripcion: req.Descripcion,
		Categoria:   req.Categoria,
		PrecioVenta: req.PrecioVenta,
		Costo:       req.Costo,
		Stock:       req.Stock,
		Activo:      true,
		CreadoEn:    time.Now().UTC(),
	}
	if err := h.productos.Crear(c.Request.Context(), p); err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *handlers) actualizarProducto(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	p, err := h.productos.PorID(c.Request.Context(), negocioID(c), id)
	if err != nil {
		responderError(c, err)
		return
	}
	var req productoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p.Nombre, p.Descripcion, p.Categoria = req.Nombre, req.Descripcion, req.Categoria
	p.PrecioVenta, p.Costo, p.Stock = req.PrecioVenta, req.Costo, req.Stock
	if err := h.productos.Actualizar(c.Request.Context(), p); err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// --- Clientes ---

type clienteReq struct {
	Nombre   string `json:"nombre" binding:"required"`
	Telefono string `json:"telefono"`
	NIT      string `json:"nit"`
}

func (h *handlers) listarClientes(c *gin.Context) {
	out, err := h.clientes.Listar(c.Request.Context(), negocioID(c))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"clientes": out})
}

func (h *handlers) crearCliente(c *gin.Context) {
	var req clienteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// NIT vacío → "CF" (consumidor final) lo normaliza el repo al persistir.
	cli := &domain.Cliente{
		ID:        uuid.New(),
		NegocioID: negocioID(c),
		Nombre:    req.Nombre,
		Telefono:  req.Telefono,
		NIT:       req.NIT,
		CreadoEn:  time.Now().UTC(),
	}
	if err := h.clientes.Crear(c.Request.Context(), cli); err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, cli)
}

// --- Cotizaciones ---

type cotizacionReq struct {
	ClienteID    uuid.UUID `json:"cliente_id" binding:"required"`
	DiasVigencia int       `json:"dias_vigencia"`
	Items        []struct {
		ProductoID uuid.UUID `json:"producto_id" binding:"required"`
		Cantidad   int64     `json:"cantidad" binding:"required,gt=0"`
	} `json:"items" binding:"required,min=1"`
}

func (h *handlers) listarCotizaciones(c *gin.Context) {
	out, err := h.cotizaciones.Listar(c.Request.Context(), negocioID(c))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"cotizaciones": out})
}

func (h *handlers) crearCotizacion(c *gin.Context) {
	var req cotizacionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in := app.CotizacionNueva{
		NegocioID:    negocioID(c),
		ClienteID:    req.ClienteID,
		DiasVigencia: req.DiasVigencia,
		CreadaPor:    usuarioID(c),
	}
	for _, it := range req.Items {
		in.Items = append(in.Items, app.ItemNuevo{ProductoID: it.ProductoID, Cantidad: it.Cantidad})
	}
	cot, err := h.svc.CrearCotizacion(c.Request.Context(), in)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, cot)
}

func (h *handlers) enviarCotizacion(c *gin.Context)  { h.transicion(c, h.svc.EnviarCotizacion) }
func (h *handlers) aceptarCotizacion(c *gin.Context) { h.transicion(c, h.svc.AceptarCotizacion) }

func (h *handlers) transicion(c *gin.Context, fn func(ctx context.Context, negocioID, id uuid.UUID) (*domain.Cotizacion, error)) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	cot, err := fn(c.Request.Context(), negocioID(c), id)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, cot)
}

type convertirReq struct {
	EsCredito bool `json:"es_credito"`
	// PermitirPedido (ADR-0012): si algún ítem no tiene stock, autoriza
	// venderlo bajo pedido en vez de rechazar la conversión completa.
	PermitirPedido bool `json:"permitir_pedido"`
}

func (h *handlers) convertirCotizacion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	var req convertirReq
	_ = c.ShouldBindJSON(&req) // body opcional; default contado, sin pedido
	v, err := h.svc.ConvertirCotizacion(c.Request.Context(), negocioID(c), id, req.EsCredito, req.PermitirPedido, usuarioID(c))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, ventaJSON(v))
}

// --- Ventas ---

type ventaReq struct {
	ClienteID      *uuid.UUID `json:"cliente_id"`
	EsCredito      bool       `json:"es_credito"`
	PermitirPedido bool       `json:"permitir_pedido"`
	Items          []struct {
		ProductoID uuid.UUID `json:"producto_id" binding:"required"`
		Cantidad   int64     `json:"cantidad" binding:"required,gt=0"`
	} `json:"items" binding:"required,min=1"`
}

func (h *handlers) listarVentas(c *gin.Context) {
	out, err := h.ventas.Listar(c.Request.Context(), negocioID(c))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ventas": out})
}

// crearVenta es el flujo de venta rápida de mostrador (el flujo que "paga
// todo lo demás"), sin pasar por una cotización previa.
func (h *handlers) crearVenta(c *gin.Context) {
	var req ventaReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in := app.VentaNueva{
		NegocioID:      negocioID(c),
		ClienteID:      req.ClienteID,
		EsCredito:      req.EsCredito,
		PermitirPedido: req.PermitirPedido,
		CreadaPor:      usuarioID(c),
	}
	for _, it := range req.Items {
		in.Items = append(in.Items, app.ItemNuevo{ProductoID: it.ProductoID, Cantidad: it.Cantidad})
	}
	v, err := h.svc.CrearVentaDirecta(c.Request.Context(), in)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, ventaJSON(v))
}

func (h *handlers) obtenerVenta(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	v, err := h.ventas.PorID(c.Request.Context(), negocioID(c), id)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, ventaJSON(v))
}

type pagoReq struct {
	Metodo     domain.MetodoPago `json:"metodo" binding:"required,oneof=efectivo tarjeta abono_fiado"`
	Monto      domain.Centavos   `json:"monto_cent" binding:"required,gt=0"`
	Referencia string            `json:"referencia_pasarela"`
}

func (h *handlers) registrarPago(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	var req pagoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	v, err := h.svc.RegistrarAbono(c.Request.Context(), app.PagoNuevo{
		NegocioID:   negocioID(c),
		VentaID:     id,
		Metodo:      req.Metodo,
		Monto:       req.Monto,
		Referencia:  req.Referencia,
		RecibidoPor: usuarioID(c),
	})
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, ventaJSON(v))
}

// entregarItem completa un ítem de venta bajo pedido cuando la mercadería
// llega del proveedor (ADR-0012): descuenta stock y lo marca entregado.
func (h *handlers) entregarItem(c *gin.Context) {
	ventaID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de venta inválido"})
		return
	}
	itemID, err := uuid.Parse(c.Param("itemId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de ítem inválido"})
		return
	}
	v, err := h.svc.EntregarItemPendiente(c.Request.Context(), negocioID(c), ventaID, itemID)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, ventaJSON(v))
}

// listarPendientes es el operativo "qué le debo entregar a quién" para
// ventas bajo pedido (ADR-0012).
func (h *handlers) listarPendientes(c *gin.Context) {
	items, err := h.ventas.ItemsPendientes(c.Request.Context(), negocioID(c))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"pendientes": items})
}

// ventaJSON expone los derivados (total, saldo) que la UI necesita sin
// recalcularlos — la autoridad del saldo es el dominio (ADR-0010).
func ventaJSON(v *domain.Venta) gin.H {
	return gin.H{
		"venta":                v,
		"total_cent":           v.Total(),
		"pagado_cent":          v.TotalPagado(),
		"saldo_pendiente_cent": v.SaldoPendiente(),
		"saldada":              v.Saldada(),
		"tiene_pendientes":     v.TienePendientes(),
	}
}
