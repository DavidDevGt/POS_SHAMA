// Package mock es el certificador de desarrollo y testing: emite
// autorizaciones falsas con la forma correcta, sin llamar a nadie.
// Se activa con FEL_PROVIDER=mock. Jamás debe usarse en producción.
package mock

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"pos-shama/internal/fel"
)

type Certificador struct {
	mu       sync.Mutex
	emitidos map[string]*fel.ResultadoCertificacion

	// FallarSiguiente permite simular indisponibilidad en tests del worker.
	FallarSiguiente bool

	// UltimaSolicitud guarda la última solicitud recibida — permite a los
	// tests del worker verificar qué datos armó el llamador (ej. NITReceptor).
	UltimaSolicitud fel.SolicitudCertificacion
}

var _ fel.Certificador = (*Certificador)(nil)

func New() *Certificador {
	return &Certificador{emitidos: make(map[string]*fel.ResultadoCertificacion)}
}

func (m *Certificador) Certificar(_ context.Context, s fel.SolicitudCertificacion) (*fel.ResultadoCertificacion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.UltimaSolicitud = s

	if m.FallarSiguiente {
		m.FallarSiguiente = false
		return nil, fel.ErrNoDisponible
	}

	num := uuid.New().String()
	res := &fel.ResultadoCertificacion{
		NumeroAutorizacion: num,
		Serie:              "MOCK",
		Numero:             fmt.Sprintf("%d", len(m.emitidos)+1),
		XML:                []byte(fmt.Sprintf("<dte tipo=%q venta=%q mock=\"true\"/>", s.Tipo, s.VentaID)),
		PDFURL:             "https://example.invalid/mock/" + num + ".pdf",
		CertificadoEn:      time.Now().UTC(),
	}
	m.emitidos[num] = res
	return res, nil
}

func (m *Certificador) ConsultarEstado(_ context.Context, numeroAutorizacion string) (*fel.ResultadoCertificacion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if res, ok := m.emitidos[numeroAutorizacion]; ok {
		return res, nil
	}
	return nil, fel.ErrRechazado
}

func (m *Certificador) Anular(_ context.Context, numeroAutorizacion string, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.emitidos[numeroAutorizacion]; !ok {
		return fel.ErrRechazado
	}
	delete(m.emitidos, numeroAutorizacion)
	return nil
}
