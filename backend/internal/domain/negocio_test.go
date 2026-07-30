package domain

import (
	"errors"
	"testing"
)

// La regla del ADR-0009: el tipo de DTE se deriva, jamás se elige a mano.
func TestTipoDocumentoPara(t *testing.T) {
	casos := []struct {
		nombre    string
		regimen   RegimenFiscal
		esCredito bool
		esperado  TipoDTE
	}{
		{"general contado emite FACT", RegimenGeneral, false, DTEFactura},
		{"general crédito (fiado) emite FCAM", RegimenGeneral, true, DTEFacturaCambiaria},
		{"pequeño contribuyente contado emite FPEQ", RegimenPequenoContribuyente, false, DTEPequenoContrib},
		{"pequeño contribuyente crédito también emite FPEQ (FCAM es solo régimen general)", RegimenPequenoContribuyente, true, DTEPequenoContrib},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cf := ConfiguracionFiscal{Regimen: c.regimen}
			tipo, err := cf.TipoDocumentoPara(c.esCredito)
			if err != nil {
				t.Fatal(err)
			}
			if tipo != c.esperado {
				t.Errorf("tipo = %s, esperaba %s", tipo, c.esperado)
			}
		})
	}

	t.Run("régimen desconocido es error, no default silencioso", func(t *testing.T) {
		cf := ConfiguracionFiscal{Regimen: "monotributo"}
		if _, err := cf.TipoDocumentoPara(false); !errors.Is(err, ErrRegimenDesconocido) {
			t.Errorf("esperaba ErrRegimenDesconocido, obtuve %v", err)
		}
	})
}

func TestCentavosString(t *testing.T) {
	casos := map[Centavos]string{
		0:     "Q0.00",
		8500:  "Q85.00",
		12345: "Q123.45",
		-500:  "-Q5.00",
	}
	for c, esperado := range casos {
		if c.String() != esperado {
			t.Errorf("%d.String() = %s, esperaba %s", int64(c), c.String(), esperado)
		}
	}
}
