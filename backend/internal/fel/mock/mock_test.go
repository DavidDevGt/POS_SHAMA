package mock

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"pos-shama/internal/fel"
)

func TestCertificarYConsultar(t *testing.T) {
	c := New()
	sol := fel.SolicitudCertificacion{VentaID: uuid.New(), Tipo: "FACT", Total: 8500}

	res, err := c.Certificar(context.Background(), sol)
	if err != nil {
		t.Fatal(err)
	}
	if res.NumeroAutorizacion == "" {
		t.Error("se esperaba un número de autorización no vacío")
	}

	consultado, err := c.ConsultarEstado(context.Background(), res.NumeroAutorizacion)
	if err != nil {
		t.Fatal(err)
	}
	if consultado.NumeroAutorizacion != res.NumeroAutorizacion {
		t.Error("la consulta no devolvió el mismo documento emitido")
	}
}

func TestConsultarEstado_Inexistente(t *testing.T) {
	c := New()
	if _, err := c.ConsultarEstado(context.Background(), "no-existe"); !errors.Is(err, fel.ErrRechazado) {
		t.Errorf("esperaba ErrRechazado, obtuve %v", err)
	}
}

func TestAnular(t *testing.T) {
	c := New()
	res, err := c.Certificar(context.Background(), fel.SolicitudCertificacion{VentaID: uuid.New()})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Anular(context.Background(), res.NumeroAutorizacion, "cliente se arrepintió"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ConsultarEstado(context.Background(), res.NumeroAutorizacion); !errors.Is(err, fel.ErrRechazado) {
		t.Error("tras anular, la consulta debía dejar de encontrar el documento")
	}
}

func TestFallarSiguiente(t *testing.T) {
	c := New()
	c.FallarSiguiente = true

	if _, err := c.Certificar(context.Background(), fel.SolicitudCertificacion{VentaID: uuid.New()}); !errors.Is(err, fel.ErrNoDisponible) {
		t.Errorf("primera llamada: esperaba ErrNoDisponible, obtuve %v", err)
	}
	// El flag se consume: la siguiente llamada debe funcionar normalmente.
	if _, err := c.Certificar(context.Background(), fel.SolicitudCertificacion{VentaID: uuid.New()}); err != nil {
		t.Errorf("segunda llamada: no debía fallar, obtuve %v", err)
	}
}
