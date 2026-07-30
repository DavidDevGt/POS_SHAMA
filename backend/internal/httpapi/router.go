// Package httpapi expone los casos de uso vía HTTP/JSON. Traduce entre el
// vocabulario HTTP (status codes, JSON) y el del dominio (errores, entidades)
// — sin reglas de negocio propias.
package httpapi

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"pos-shama/internal/app"
	"pos-shama/internal/storage"
)

type Deps struct {
	Service      *app.Service
	Productos    storage.ProductoRepo
	Clientes     storage.ClienteRepo
	Cotizaciones storage.CotizacionRepo
	Ventas       storage.VentaRepo
	Log          *slog.Logger
	Env          string
}

func NewRouter(d Deps) *gin.Engine {
	if d.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery(), requestLogger(d.Log))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	h := &handlers{svc: d.Service, productos: d.Productos, clientes: d.Clientes, cotizaciones: d.Cotizaciones, ventas: d.Ventas}

	v1 := r.Group("/api/v1")
	v1.Use(authStub(), tenant())
	{
		v1.GET("/productos", h.listarProductos)
		v1.POST("/productos", h.crearProducto)
		v1.PUT("/productos/:id", h.actualizarProducto)

		v1.GET("/clientes", h.listarClientes)
		v1.POST("/clientes", h.crearCliente)

		v1.GET("/cotizaciones", h.listarCotizaciones)
		v1.POST("/cotizaciones", h.crearCotizacion)
		v1.POST("/cotizaciones/:id/enviar", h.enviarCotizacion)
		v1.POST("/cotizaciones/:id/aceptar", h.aceptarCotizacion)
		v1.POST("/cotizaciones/:id/convertir", h.convertirCotizacion)

		v1.GET("/ventas", h.listarVentas)
		v1.POST("/ventas", h.crearVenta)
		v1.GET("/ventas/:id", h.obtenerVenta)
		v1.POST("/ventas/:id/pagos", h.registrarPago)
		// Venta bajo pedido (ADR-0012): completar un ítem cuando llega la
		// mercadería. Ruta de reporte aparte (no /ventas/algo) para no
		// chocar con el wildcard /ventas/:id del árbol de rutas de Gin.
		v1.POST("/ventas/:id/items/:itemId/entregar", h.entregarItem)
		v1.GET("/entregas-pendientes", h.listarPendientes)
	}

	return r
}
