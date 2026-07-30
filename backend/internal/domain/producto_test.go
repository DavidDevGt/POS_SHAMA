package domain

import (
	"errors"
	"testing"
)

func TestProductoValidar(t *testing.T) {
	base := func() Producto {
		return Producto{Nombre: "Cemento 42.5kg", PrecioVenta: 8500, Costo: 6000, Stock: 10}
	}

	casos := []struct {
		nombre  string
		mutar   func(*Producto)
		esperar error
	}{
		{"válido", func(p *Producto) {}, nil},
		{"precio en cero es válido (no hay CHECK > 0 en la BD)", func(p *Producto) { p.PrecioVenta = 0 }, nil},
		{"costo en cero es válido", func(p *Producto) { p.Costo = 0 }, nil},
		{"nombre vacío", func(p *Producto) { p.Nombre = "" }, ErrNombreRequerido},
		{"nombre solo espacios", func(p *Producto) { p.Nombre = "   " }, ErrNombreRequerido},
		{"precio negativo", func(p *Producto) { p.PrecioVenta = -1 }, ErrMontoNegativo},
		{"costo negativo", func(p *Producto) { p.Costo = -1 }, ErrMontoNegativo},
		{"stock negativo", func(p *Producto) { p.Stock = -1 }, ErrStockNegativo},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := base()
			c.mutar(&p)
			err := p.Validar()
			if c.esperar == nil {
				if err != nil {
					t.Errorf("Validar() = %v, esperaba nil", err)
				}
				return
			}
			if !errors.Is(err, c.esperar) {
				t.Errorf("Validar() = %v, esperaba %v", err, c.esperar)
			}
		})
	}
}
