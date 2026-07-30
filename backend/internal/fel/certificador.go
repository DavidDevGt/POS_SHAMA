// Package fel define la frontera entre el dominio y los certificadores de
// facturación electrónica. El resto del sistema depende SOLO de la interfaz
// Certificador — nunca de un proveedor concreto (ADR-0005). Cambiar de
// certificador (o de país) es escribir una implementación nueva, no tocar
// el módulo de ventas.
package fel

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"pos-shama/internal/domain"
)

var (
	// ErrRechazado: el certificador procesó la solicitud y la rechazó
	// (datos inválidos, NIT inexistente). Reintentar sin corregir es inútil.
	ErrRechazado = errors.New("fel: el certificador rechazó el documento")
	// ErrNoDisponible: fallo transitorio (red, caída del proveedor).
	// El worker de certificación reintenta (ADR-0011).
	ErrNoDisponible = errors.New("fel: certificador no disponible")
)

// ItemDTE es la línea de detalle en el vocabulario del dominio, no en el
// formato de ningún proveedor. Cada implementación traduce a su formato.
type ItemDTE struct {
	Descripcion    string
	Cantidad       int64
	PrecioUnitario domain.Centavos
}

// SolicitudCertificacion contiene todo lo que cualquier certificador
// necesita para emitir un DTE. Nota: incluye el régimen congelado al
// momento de la venta (ADR-0009/0011), no el actual del negocio.
type SolicitudCertificacion struct {
	VentaID      uuid.UUID
	Tipo         domain.TipoDTE
	NITEmisor    string
	NITReceptor  string // "CF" si es consumidor final
	Items        []ItemDTE
	Total        domain.Centavos
	FechaEmision time.Time
}

// ResultadoCertificacion es la respuesta ya validada de un certificador.
type ResultadoCertificacion struct {
	NumeroAutorizacion string
	Serie              string
	Numero             string
	XML                []byte
	PDFURL             string
	CertificadoEn      time.Time
}

// Certificador expone las tres operaciones que el dominio necesita.
// La regla de qué tipo de DTE emitir NO vive aquí (vive en
// domain.ConfiguracionFiscal) — la interfaz se mantiene genérica
// entre proveedores y países.
type Certificador interface {
	Certificar(ctx context.Context, s SolicitudCertificacion) (*ResultadoCertificacion, error)
	ConsultarEstado(ctx context.Context, numeroAutorizacion string) (*ResultadoCertificacion, error)
	Anular(ctx context.Context, numeroAutorizacion string, motivo string) error
}
