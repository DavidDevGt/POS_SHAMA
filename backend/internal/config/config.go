// Package config carga la configuración desde variables de entorno.
// Sin librerías: el conjunto de variables es chico y explícito.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port        string
	Env         string // development | production
	DatabaseURL string

	// FEL (ADR-0005): "mock" en desarrollo, "infile" cuando exista el spike.
	FELProvider     string
	InfileBaseURL   string
	InfileAPIKey    string
	InfileNITEmisor string

	// Worker de certificación asíncrona (ADR-0011).
	CertWorkerInterval time.Duration
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:            envOr("API_PORT", "8080"),
		Env:             envOr("API_ENV", "development"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		FELProvider:     envOr("FEL_PROVIDER", "mock"),
		InfileBaseURL:   os.Getenv("INFILE_BASE_URL"),
		InfileAPIKey:    os.Getenv("INFILE_API_KEY"),
		InfileNITEmisor: os.Getenv("INFILE_NIT_EMISOR"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("config: DATABASE_URL es obligatoria")
	}
	if cfg.FELProvider == "infile" && cfg.InfileAPIKey == "" {
		return nil, fmt.Errorf("config: FEL_PROVIDER=infile requiere INFILE_API_KEY")
	}
	if cfg.Env == "production" && cfg.FELProvider == "mock" {
		// El certificador mock emite autorizaciones falsas: en producción
		// sería emitir facturas sin validez legal sin que nadie lo note.
		return nil, fmt.Errorf("config: FEL_PROVIDER=mock está prohibido en producción")
	}

	seconds, err := strconv.Atoi(envOr("CERT_WORKER_INTERVAL_SECONDS", "15"))
	if err != nil || seconds < 1 {
		return nil, fmt.Errorf("config: CERT_WORKER_INTERVAL_SECONDS inválido")
	}
	cfg.CertWorkerInterval = time.Duration(seconds) * time.Second

	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
