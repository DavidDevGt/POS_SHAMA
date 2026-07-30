package domain

import (
	"time"

	"github.com/google/uuid"
)

type Producto struct {
	ID            uuid.UUID
	NegocioID     uuid.UUID
	Nombre        string
	Descripcion   string
	Categoria     string
	PrecioVenta   Centavos
	Costo         Centavos
	Stock         int64
	Activo        bool
	CreadoEn      time.Time
	ActualizadoEn time.Time
}
