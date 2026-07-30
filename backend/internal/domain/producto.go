package domain

import (
	"strings"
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

// Validar refleja los mismos invariantes que ya exigen los CHECK de la
// tabla producto — es una red de seguridad para cualquier llamador que no
// pase por los tags de Gin en httpapi (batch import futuro, otra API, uso
// directo del repo), no un reemplazo de esa validación de UX.
func (p Producto) Validar() error {
	if strings.TrimSpace(p.Nombre) == "" {
		return ErrNombreRequerido
	}
	if p.PrecioVenta < 0 || p.Costo < 0 {
		return ErrMontoNegativo
	}
	if p.Stock < 0 {
		return ErrStockNegativo
	}
	return nil
}
