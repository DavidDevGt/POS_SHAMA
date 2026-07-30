package domain

import (
	"errors"
	"testing"
)

func TestClienteValidar(t *testing.T) {
	t.Run("nombre vacío", func(t *testing.T) {
		c := Cliente{Nombre: ""}
		if err := c.Validar(); !errors.Is(err, ErrNombreRequerido) {
			t.Errorf("Validar() = %v, esperaba ErrNombreRequerido", err)
		}
	})

	t.Run("nombre solo espacios", func(t *testing.T) {
		c := Cliente{Nombre: "   "}
		if err := c.Validar(); !errors.Is(err, ErrNombreRequerido) {
			t.Errorf("Validar() = %v, esperaba ErrNombreRequerido", err)
		}
	})

	// Sin NIT ni Telefono no hay error: ningún ADR define un formato
	// obligatorio para esos campos (ver ADR-0007) — inventarlo aquí sería
	// una regla de negocio no respaldada.
	t.Run("nombre válido sin NIT ni teléfono", func(t *testing.T) {
		c := Cliente{Nombre: "Zulema Pérez"}
		if err := c.Validar(); err != nil {
			t.Errorf("Validar() = %v, esperaba nil", err)
		}
	})
}
