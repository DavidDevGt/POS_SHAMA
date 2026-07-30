package domain

import (
	"time"

	"github.com/google/uuid"
)

// EstadoCotizacion — máquina de estados explícita (ADR-0004):
//
//	draft → sent → accepted → converted_to_sale
//	draft/sent → expired
//
// Ninguna transición de Cotización afecta stock ni caja. Solo la creación
// de una Venta lo hace.
type EstadoCotizacion string

const (
	CotizacionDraft      EstadoCotizacion = "draft"
	CotizacionSent       EstadoCotizacion = "sent"
	CotizacionAccepted   EstadoCotizacion = "accepted"
	CotizacionExpired    EstadoCotizacion = "expired"
	CotizacionConvertida EstadoCotizacion = "converted_to_sale"
)

type CotizacionItem struct {
	ID             uuid.UUID
	ProductoID     uuid.UUID
	Descripcion    string // se congela al cotizar: si el producto cambia después, la cotización no
	Cantidad       int64
	PrecioUnitario Centavos
}

func (i CotizacionItem) Subtotal() Centavos {
	return Centavos(i.Cantidad) * i.PrecioUnitario
}

type Cotizacion struct {
	ID              uuid.UUID
	NegocioID       uuid.UUID
	ClienteID       uuid.UUID
	Estado          EstadoCotizacion
	Items           []CotizacionItem
	FechaExpiracion time.Time
	CreadaPor       uuid.UUID // Usuario
	CreadaEn        time.Time
	// VentaID se llena solo al convertir; la cotización queda inmutable como
	// registro histórico de "qué se ofreció".
	VentaID *uuid.UUID
}

func (c *Cotizacion) Total() Centavos {
	var t Centavos
	for _, i := range c.Items {
		t += i.Subtotal()
	}
	return t
}

func (c *Cotizacion) Vencida(ahora time.Time) bool {
	return ahora.After(c.FechaExpiracion)
}

// Enviar marca la cotización como compartida con el cliente (WhatsApp/link).
// Si ya venció, implementa la transición por tiempo del diagrama de estados
// (data-model.md: "Draft --> Expired: vence sin enviar") en vez de dejarla
// indefinidamente en draft — el llamador (app.transicionCotizacion) persiste
// ese cambio aunque la operación pedida no se haya completado.
func (c *Cotizacion) Enviar(ahora time.Time) error {
	if c.Estado != CotizacionDraft {
		return ErrTransicionInvalida
	}
	if c.Vencida(ahora) {
		_ = c.Expirar() // el guard de arriba ya garantiza draft: no puede fallar
		return ErrCotizacionVencida
	}
	c.Estado = CotizacionSent
	return nil
}

// Aceptar registra que el cliente confirmó la cotización. Igual que Enviar,
// si venció implementa la transición por tiempo "Sent --> Expired" en vez
// de dejar la cotización estancada en sent para siempre.
func (c *Cotizacion) Aceptar(ahora time.Time) error {
	if c.Estado != CotizacionSent {
		return ErrTransicionInvalida
	}
	if c.Vencida(ahora) {
		_ = c.Expirar() // el guard de arriba ya garantiza sent: no puede fallar
		return ErrCotizacionVencida
	}
	c.Estado = CotizacionAccepted
	return nil
}

// Expirar es idempotente sobre draft/sent; desde otros estados es inválida.
func (c *Cotizacion) Expirar() error {
	switch c.Estado {
	case CotizacionDraft, CotizacionSent:
		c.Estado = CotizacionExpired
		return nil
	default:
		return ErrTransicionInvalida
	}
}

// ConvertirEnVenta materializa la frontera Cotización/Venta (ADR-0004):
// COPIA los ítems a una Venta nueva — nunca muta la cotización in-place.
// La Venta resultante es quien descuenta stock y genera DTE, no este método:
// eso ocurre al persistirla (transaccionalmente) en la capa de aplicación.
func (c *Cotizacion) ConvertirEnVenta(ahora time.Time, esCredito bool, creadaPor uuid.UUID) (*Venta, error) {
	if c.Estado == CotizacionConvertida {
		return nil, ErrCotizacionYaConvertida
	}
	if c.Estado != CotizacionAccepted {
		return nil, ErrTransicionInvalida
	}
	if len(c.Items) == 0 {
		return nil, ErrSinItems
	}

	venta := &Venta{
		ID:                  uuid.New(),
		NegocioID:           c.NegocioID,
		ClienteID:           &c.ClienteID,
		CotizacionOrigenID:  &c.ID,
		EsCredito:           esCredito,
		EstadoCertificacion: CertificacionPendiente,
		CreadaPor:           creadaPor,
		CreadaEn:            ahora,
	}
	for _, it := range c.Items {
		venta.Items = append(venta.Items, VentaItem{
			ID:             uuid.New(),
			ProductoID:     it.ProductoID,
			Descripcion:    it.Descripcion,
			Cantidad:       it.Cantidad,
			PrecioUnitario: it.PrecioUnitario,
			// El estado real (inmediato o bajo pedido) lo decide la capa de
			// aplicación contra el stock actual (ADR-0012); aquí solo se
			// inicializa al valor común para no dejar el campo vacío.
			EstadoEntrega: EntregaInmediata,
		})
	}

	c.Estado = CotizacionConvertida
	c.VentaID = &venta.ID
	return venta, nil
}
