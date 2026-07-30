package domain

import (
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
