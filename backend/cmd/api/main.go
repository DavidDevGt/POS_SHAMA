// cmd/api es el punto de entrada del backend: carga configuración, arma las
// dependencias (composition root) y levanta el servidor HTTP y el worker de
// certificación. Aquí — y solo aquí — se decide qué implementación concreta
// satisface cada interfaz.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pos-shama/internal/app"
	"pos-shama/internal/config"
	"pos-shama/internal/fel"
	"pos-shama/internal/fel/infile"
	felmock "pos-shama/internal/fel/mock"
	"pos-shama/internal/httpapi"
	"pos-shama/internal/storage/postgres"
	"pos-shama/internal/worker"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Repos concretos → interfaces del dominio.
	productos := postgres.NewProductoRepo(pool)
	clientes := postgres.NewClienteRepo(pool)
	cotizaciones := postgres.NewCotizacionRepo(pool)
	ventas := postgres.NewVentaRepo(pool)
	negocios := postgres.NewNegocioRepo(pool)

	// Certificador según configuración (ADR-0005). config.Load ya garantiza
	// que mock no llega a producción.
	var certificador fel.Certificador
	switch cfg.FELProvider {
	case "infile":
		certificador = infile.New(infile.Config{
			BaseURL:   cfg.InfileBaseURL,
			APIKey:    cfg.InfileAPIKey,
			NITEmisor: cfg.InfileNITEmisor,
		})
	case "mock":
		certificador = felmock.New()
		log.Warn("FEL en modo mock: las autorizaciones emitidas NO son válidas")
	default:
		return fmt.Errorf("FEL_PROVIDER desconocido: %q", cfg.FELProvider)
	}

	svc := app.NewService(productos, clientes, cotizaciones, ventas, negocios)

	// Worker de certificación asíncrona (ADR-0011).
	certWorker := worker.NewCertificacion(ventas, clientes, negocios, certificador, cfg.CertWorkerInterval, log)
	go certWorker.Run(ctx)

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: httpapi.NewRouter(httpapi.Deps{
			Service:      svc,
			Productos:    productos,
			Clientes:     clientes,
			Cotizaciones: cotizaciones,
			Ventas:       ventas,
			Log:          log,
			Env:          cfg.Env,
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("API escuchando", "puerto", cfg.Port, "env", cfg.Env, "fel", cfg.FELProvider)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	log.Info("apagando…")
	return srv.Shutdown(shutdownCtx)
}
