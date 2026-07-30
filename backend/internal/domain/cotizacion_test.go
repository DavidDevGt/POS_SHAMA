package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func cotizacionDePrueba(estado EstadoCotizacion) *Cotizacion {
	return &Cotizacion{
		ID:        uuid.New(),
		NegocioID: uuid.New(),
		ClienteID: uuid.New(),
		Estado:    estado,
		Items: []CotizacionItem{
			{ID: uuid.New(), ProductoID: uuid.New(), Descripcion: "Cemento 42.5kg", Cantidad: 10, PrecioUnitario: 8500},
			{ID: uuid.New(), ProductoID: uuid.New(), Descripcion: "Arena m³", Cantidad: 2, PrecioUnitario: 15000},
		},
		FechaExpiracion: time.Now().Add(24 * time.Hour),
		CreadaPor:       uuid.New(),
		CreadaEn:        time.Now(),
	}
}

func TestCotizacionMaquinaDeEstados(t *testing.T) {
	ahora := time.Now()

	t.Run("flujo feliz draft→sent→accepted→converted", func(t *testing.T) {
		c := cotizacionDePrueba(CotizacionDraft)
		if err := c.Enviar(ahora); err != nil {
			t.Fatalf("Enviar: %v", err)
		}
		if err := c.Aceptar(ahora); err != nil {
			t.Fatalf("Aceptar: %v", err)
		}
		v, err := c.ConvertirEnVenta(ahora, false, uuid.New())
		if err != nil {
			t.Fatalf("ConvertirEnVenta: %v", err)
		}
		if c.Estado != CotizacionConvertida {
			t.Errorf("estado = %s, esperaba %s", c.Estado, CotizacionConvertida)
		}
		if c.VentaID == nil || *c.VentaID != v.ID {
			t.Error("la cotización no quedó enlazada a la venta")
		}
	})

	t.Run("no se puede aceptar sin enviar", func(t *testing.T) {
		c := cotizacionDePrueba(CotizacionDraft)
		if err := c.Aceptar(ahora); !errors.Is(err, ErrTransicionInvalida) {
			t.Errorf("esperaba ErrTransicionInvalida, obtuve %v", err)
		}
	})

	t.Run("no se puede convertir dos veces", func(t *testing.T) {
		c := cotizacionDePrueba(CotizacionAccepted)
		if _, err := c.ConvertirEnVenta(ahora, false, uuid.New()); err != nil {
			t.Fatalf("primera conversión: %v", err)
		}
		if _, err := c.ConvertirEnVenta(ahora, false, uuid.New()); !errors.Is(err, ErrCotizacionYaConvertida) {
			t.Errorf("esperaba ErrCotizacionYaConvertida, obtuve %v", err)
		}
	})

	t.Run("vencida no se puede enviar ni aceptar, y queda expired (transición por tiempo)", func(t *testing.T) {
		c := cotizacionDePrueba(CotizacionDraft)
		c.FechaExpiracion = ahora.Add(-time.Hour)
		if err := c.Enviar(ahora); !errors.Is(err, ErrCotizacionVencida) {
			t.Errorf("Enviar vencida: esperaba ErrCotizacionVencida, obtuve %v", err)
		}
		if c.Estado != CotizacionExpired {
			t.Errorf("tras Enviar vencida, Estado = %s, esperaba %s (data-model.md: Draft --> Expired)", c.Estado, CotizacionExpired)
		}

		c2 := cotizacionDePrueba(CotizacionSent)
		c2.FechaExpiracion = ahora.Add(-time.Hour)
		if err := c2.Aceptar(ahora); !errors.Is(err, ErrCotizacionVencida) {
			t.Errorf("Aceptar vencida: esperaba ErrCotizacionVencida, obtuve %v", err)
		}
		if c2.Estado != CotizacionExpired {
			t.Errorf("tras Aceptar vencida, Estado = %s, esperaba %s (data-model.md: Sent --> Expired)", c2.Estado, CotizacionExpired)
		}
	})

	t.Run("expirar solo desde draft o sent", func(t *testing.T) {
		for _, estado := range []EstadoCotizacion{CotizacionDraft, CotizacionSent} {
			c := cotizacionDePrueba(estado)
			if err := c.Expirar(); err != nil {
				t.Errorf("Expirar desde %s: %v", estado, err)
			}
		}
		c := cotizacionDePrueba(CotizacionConvertida)
		if err := c.Expirar(); !errors.Is(err, ErrTransicionInvalida) {
			t.Errorf("Expirar desde convertida: esperaba ErrTransicionInvalida, obtuve %v", err)
		}
	})
}

func TestConvertirEnVentaCopiaItems(t *testing.T) {
	c := cotizacionDePrueba(CotizacionAccepted)
	v, err := c.ConvertirEnVenta(time.Now(), true, uuid.New())
	if err != nil {
		t.Fatal(err)
	}

	if len(v.Items) != len(c.Items) {
		t.Fatalf("ítems copiados = %d, esperaba %d", len(v.Items), len(c.Items))
	}
	// La copia preserva contenido pero con identidad propia: la cotización
	// queda como registro histórico intacto (ADR-0004).
	for i, vi := range v.Items {
		ci := c.Items[i]
		if vi.ID == ci.ID {
			t.Error("el ítem de venta reutiliza el ID del ítem de cotización — debe ser una copia con identidad propia")
		}
		if vi.ProductoID != ci.ProductoID || vi.Cantidad != ci.Cantidad || vi.PrecioUnitario != ci.PrecioUnitario {
			t.Error("la copia alteró contenido del ítem")
		}
	}
	if v.Total() != c.Total() {
		t.Errorf("total venta = %v, total cotización = %v", v.Total(), c.Total())
	}
	if !v.EsCredito {
		t.Error("EsCredito no se propagó")
	}
	if v.EstadoCertificacion != CertificacionPendiente {
		t.Errorf("una venta nueva debe nacer %s", CertificacionPendiente)
	}
}
