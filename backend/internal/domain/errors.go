package domain

import "errors"

// Errores de dominio. Las capas externas (HTTP, worker) los traducen a su
// propio vocabulario (códigos de estado, reintentos); el dominio solo declara
// qué reglas se violaron.
var (
	ErrTransicionInvalida     = errors.New("transición de estado no permitida")
	ErrCotizacionVencida      = errors.New("la cotización está vencida")
	ErrCotizacionYaConvertida = errors.New("la cotización ya fue convertida en venta")
	ErrSinItems               = errors.New("el documento no tiene ítems")
	ErrMontoInvalido          = errors.New("el monto debe ser mayor que cero")
	ErrPagoExcedeSaldo        = errors.New("el pago excede el saldo pendiente de la venta")
	ErrRegimenDesconocido     = errors.New("régimen fiscal desconocido")
	ErrNoEncontrado           = errors.New("recurso no encontrado")
	// ErrStockInsuficiente ocurre cuando un ítem no tiene stock y el vendedor
	// no autorizó venderlo bajo pedido (ADR-0012). No es un error del
	// sistema: es una decisión de negocio que la UI debe ofrecer resolver
	// (autorizar pedido) o cancelar, nunca un 500 genérico.
	ErrStockInsuficiente = errors.New("stock insuficiente para este ítem")
	// ErrItemNoPendiente: se intentó "entregar" un ítem que ya fue entregado
	// o que nunca quedó pendiente — no hay nada que completar.
	ErrItemNoPendiente = errors.New("el ítem no está pendiente de entrega")

	// Validaciones de Producto/Cliente (defensa en profundidad: reflejan los
	// mismos CHECK que ya existen en la base, para que ningún llamador que no
	// pase por HTTP —importación por lote, otra API futura— pueda saltárselos).
	ErrNombreRequerido = errors.New("el nombre es obligatorio")
	ErrMontoNegativo   = errors.New("el monto no puede ser negativo")
	ErrStockNegativo   = errors.New("el stock no puede ser negativo")
)
