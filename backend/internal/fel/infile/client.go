// Package infile implementa fel.Certificador contra la API de INFILE.
//
// ESTADO: esqueleto. El detalle real de la API (endpoints, formato XML del
// DTE, autenticación) se conocerá en el spike contra el ambiente de pruebas
// de la SAT — riesgo #1 del documento maestro. La estructura (traducción
// dominio→proveedor, manejo de errores transitorios vs. rechazos) ya es
// definitiva; solo falta el contenido de las llamadas.
package infile

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"pos-shama/internal/fel"
)

type Config struct {
	BaseURL   string
	APIKey    string
	NITEmisor string
}

type Client struct {
	cfg  Config
	http *http.Client
}

// compile-time check: Client implementa la interfaz del dominio.
var _ fel.Certificador = (*Client)(nil)

func New(cfg Config) *Client {
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Certificar(ctx context.Context, s fel.SolicitudCertificacion) (*fel.ResultadoCertificacion, error) {
	// TODO(spike-infile): construir el XML del DTE según el esquema FEL de la
	// SAT, firmarlo/enviarlo al endpoint de certificación de INFILE y mapear
	// la respuesta. Distinguir rechazo (fel.ErrRechazado) de indisponibilidad
	// (fel.ErrNoDisponible) según el código de respuesta.
	return nil, fmt.Errorf("%w: integración INFILE pendiente de spike", fel.ErrNoDisponible)
}

func (c *Client) ConsultarEstado(ctx context.Context, numeroAutorizacion string) (*fel.ResultadoCertificacion, error) {
	// TODO(spike-infile): endpoint de consulta por número de autorización.
	return nil, fmt.Errorf("%w: integración INFILE pendiente de spike", fel.ErrNoDisponible)
}

func (c *Client) Anular(ctx context.Context, numeroAutorizacion string, motivo string) error {
	// TODO(spike-infile): la anulación en FEL es un DTE de anulación, no un
	// DELETE — modelarla así cuando se implemente.
	return fmt.Errorf("%w: integración INFILE pendiente de spike", fel.ErrNoDisponible)
}
