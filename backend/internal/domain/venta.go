package domain

import (
	"time"

	"github.com/google/uuid"
)

// EstadoCertificacion — la certificación FEL es asíncrona (ADR-0011): la
// venta se completa local y el DTE se emite cuando hay red, con reintentos.
type EstadoCertificacion string

const (
	CertificacionPendiente EstadoCertificacion = "pendiente_certificacion"
	CertificacionEmitida   EstadoCertificacion = "certificada"
	CertificacionError     EstadoCertificacion = "error_certificacion"
)

type MetodoPago string

const (
	PagoEfectivo MetodoPago = "efectivo"
	// PagoTarjeta guarda solo el token/referencia de la pasarela — el PAN
	// jamás entra al sistema (ADR-0006).
	PagoTarjeta    MetodoPago = "tarjeta"
	PagoAbonoFiado MetodoPago = "abono_fiado"
)

// EstadoEntregaItem — venta bajo pedido (ADR-0012): la factura de una venta
// se emite igual sin importar si el producto ya está en el local (el
// negocio confirmó que si el cliente pide factura, se le da). Lo único que
// cambia cuando no hay stock es CUÁNDO sale el ítem, no si se cobra o se
// certifica. Por eso este estado vive en el ítem, no crea una entidad ni
// una máquina de estados fiscal paralela a Venta.
type EstadoEntregaItem string

const (
	// EntregaInmediata: había stock; se descontó al crear la venta.
	EntregaInmediata EstadoEntregaItem = "entregado"
	// EntregaPendiente: no había stock; el vendedor autorizó vender bajo
	// pedido para este ítem. El stock se descuenta después, al entregarlo
	// (VentaEntregarItem), nunca en la creación.
	EntregaPendiente EstadoEntregaItem = "pendiente_abastecimiento"
)

type VentaItem struct {
	ID             uuid.UUID
	ProductoID     uuid.UUID
	Descripcion    string
	Cantidad       int64
	PrecioUnitario Centavos
	EstadoEntrega  EstadoEntregaItem
}

func (i VentaItem) Subtotal() Centavos {
	return Centavos(i.Cantidad) * i.PrecioUnitario
}

type Pago struct {
	ID      uuid.UUID
	VentaID uuid.UUID
	Metodo  MetodoPago
	Monto   Centavos
	// ReferenciaPasarela es el token/ID de transacción devuelto por la
	// pasarela cuando Metodo == tarjeta. Nunca datos de tarjeta.
	ReferenciaPasarela string
	RecibidoPor        uuid.UUID // Usuario
	RecibidoEn         time.Time
}

// Venta es el compromiso confirmado: descuenta stock, entra a reportes y
// genera DTE. El fiado es una Venta a crédito con pagos parciales (ADR-0010);
// el saldo SIEMPRE se deriva, nunca se almacena.
type Venta struct {
	ID                  uuid.UUID
	NegocioID           uuid.UUID
	ClienteID           *uuid.UUID // nil = consumidor final sin registrar
	CotizacionOrigenID  *uuid.UUID // nil si la venta no nació de una cotización
	Items               []VentaItem
	Pagos               []Pago
	EsCredito           bool // fiado → FCAM bajo régimen general (ADR-0009/0010)
	EstadoCertificacion EstadoCertificacion
	// RegimenAlVender congela el régimen fiscal vigente al momento de la
	// venta: si el negocio cambia de régimen antes de que una venta
	// pendiente se certifique, se certifica con este, no con el actual
	// (caso borde documentado en ADR-0009 y ADR-0011).
	RegimenAlVender RegimenFiscal
	CreadaPor       uuid.UUID
	CreadaEn        time.Time
}

func (v *Venta) Total() Centavos {
	var t Centavos
	for _, i := range v.Items {
		t += i.Subtotal()
	}
	return t
}

func (v *Venta) TotalPagado() Centavos {
	var t Centavos
	for _, p := range v.Pagos {
		t += p.Monto
	}
	return t
}

// SaldoPendiente es derivado por diseño (ADR-0010): un campo almacenado
// puede divergir de sus pagos bajo sincronización offline; una derivación no.
func (v *Venta) SaldoPendiente() Centavos {
	return v.Total() - v.TotalPagado()
}

func (v *Venta) Saldada() bool {
	return v.SaldoPendiente() <= 0
}

// RegistrarPago añade un cobro (o abono de fiado) validando el saldo.
func (v *Venta) RegistrarPago(p Pago) error {
	if p.Monto <= 0 {
		return ErrMontoInvalido
	}
	if p.Monto > v.SaldoPendiente() {
		return ErrPagoExcedeSaldo
	}
	p.VentaID = v.ID
	v.Pagos = append(v.Pagos, p)
	return nil
}

// TienePendientes indica si la venta tiene algún ítem bajo pedido sin
// entregar todavía — útil para el operativo ("qué le debo a quién").
func (v *Venta) TienePendientes() bool {
	for _, it := range v.Items {
		if it.EstadoEntrega == EntregaPendiente {
			return true
		}
	}
	return false
}

// MarcarItemEntregado completa un ítem bajo pedido cuando la mercadería ya
// llegó y se le entrega al cliente. El descuento de stock lo hace la capa
// de storage en la misma operación (necesita tocar Producto); aquí solo se
// valida la transición y se refleja el nuevo estado en memoria.
func (v *Venta) MarcarItemEntregado(itemID uuid.UUID) (*VentaItem, error) {
	for i := range v.Items {
		if v.Items[i].ID != itemID {
			continue
		}
		if v.Items[i].EstadoEntrega != EntregaPendiente {
			return nil, ErrItemNoPendiente
		}
		v.Items[i].EstadoEntrega = EntregaInmediata
		return &v.Items[i], nil
	}
	return nil, ErrNoEncontrado
}
