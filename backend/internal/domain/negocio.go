package domain

import (
	"time"

	"github.com/google/uuid"
)

// RegimenFiscal es una propiedad del NIT del negocio, no de la transacción.
// Ver ADR-0009: el flujo de venta jamás pregunta nada fiscal.
type RegimenFiscal string

const (
	RegimenGeneral              RegimenFiscal = "general"
	RegimenPequenoContribuyente RegimenFiscal = "pequeno_contribuyente"
)

// TipoDTE es el tipo de documento tributario electrónico según la SAT.
type TipoDTE string

const (
	DTEFactura          TipoDTE = "FACT" // régimen general, contado
	DTEFacturaCambiaria TipoDTE = "FCAM" // régimen general, crédito/fiado
	DTEPequenoContrib   TipoDTE = "FPEQ" // pequeño contribuyente
)

// Negocio es el tenant del sistema.
type Negocio struct {
	ID       uuid.UUID
	Nombre   string
	Telefono string
	CreadoEn time.Time
}

// ConfiguracionFiscal se define una vez por negocio y es de solo lectura en
// los dispositivos POS (se edita únicamente vía backend, ver data-model.md).
type ConfiguracionFiscal struct {
	NegocioID    uuid.UUID
	NIT          string
	Regimen      RegimenFiscal
	Certificador string // identificador del proveedor configurado (ej. "infile")
}

// TipoDocumentoPara deriva el tipo de DTE a emitir. Es LA regla del ADR-0009:
// vive aquí, en el dominio — nunca en la UI ni en la interfaz del certificador.
func (c ConfiguracionFiscal) TipoDocumentoPara(ventaACredito bool) (TipoDTE, error) {
	switch c.Regimen {
	case RegimenPequenoContribuyente:
		// El pequeño contribuyente emite FPEQ también en ventas a crédito;
		// la FCAM es exclusiva del régimen general.
		return DTEPequenoContrib, nil
	case RegimenGeneral:
		if ventaACredito {
			return DTEFacturaCambiaria, nil
		}
		return DTEFactura, nil
	default:
		return "", ErrRegimenDesconocido
	}
}
