package domain

import (
	"time"

	"github.com/google/uuid"
)

// DTE es el resultado de certificar una Venta ante la SAT vía un
// certificador autorizado. El sistema lo solicita, nunca lo firma
// (ADR-0005); y lo solicita de forma asíncrona (ADR-0011).
type DTE struct {
	ID      uuid.UUID
	VentaID uuid.UUID
	Tipo    TipoDTE
	// NumeroAutorizacion es el UUID de autorización que asigna la SAT
	// a través del certificador. Sin él, el documento no existe legalmente.
	NumeroAutorizacion string
	Serie              string
	Numero             string
	XML                []byte // documento certificado tal como lo devolvió el certificador
	PDFURL             string
	CertificadoEn      time.Time
}
