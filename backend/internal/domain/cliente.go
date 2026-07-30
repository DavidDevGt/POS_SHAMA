package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Cliente struct {
	ID        uuid.UUID
	NegocioID uuid.UUID
	Nombre    string
	// Telefono es la clave del canal WhatsApp (deep-link wa.me, ADR-0007).
	Telefono string
	// NIT del cliente para facturación; "CF" (consumidor final) si no da NIT.
	NIT      string
	CreadoEn time.Time
}

// Validar exige solo lo que ningún ADR deja abierto a interpretación: el
// nombre. Deliberadamente no valida formato de Telefono ni de NIT — ningún
// ADR especifica esas reglas, e inventarlas sería una decisión de negocio
// que no corresponde tomar aquí.
func (c Cliente) Validar() error {
	if strings.TrimSpace(c.Nombre) == "" {
		return ErrNombreRequerido
	}
	return nil
}
