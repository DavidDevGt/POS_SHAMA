// Package worker implementa la certificación FEL asíncrona (ADR-0011):
// recorre las ventas pendiente_certificacion y solicita su DTE al
// certificador, distinguiendo fallos transitorios (se reintentan solos en
// el próximo ciclo) de rechazos (requieren corrección humana).
package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"pos-shama/internal/domain"
	"pos-shama/internal/fel"
	"pos-shama/internal/storage"
)

type Certificacion struct {
	ventas       storage.VentaRepo
	clientes     storage.ClienteRepo
	negocios     storage.NegocioRepo
	certificador fel.Certificador
	intervalo    time.Duration
	log          *slog.Logger
}

func NewCertificacion(
	ventas storage.VentaRepo,
	clientes storage.ClienteRepo,
	negocios storage.NegocioRepo,
	certificador fel.Certificador,
	intervalo time.Duration,
	log *slog.Logger,
) *Certificacion {
	return &Certificacion{
		ventas:       ventas,
		clientes:     clientes,
		negocios:     negocios,
		certificador: certificador,
		intervalo:    intervalo,
		log:          log,
	}
}

// Run bloquea hasta que el contexto se cancele. Se lanza como goroutine
// desde main; es el único lugar del sistema que llama al certificador.
func (w *Certificacion) Run(ctx context.Context) {
	ticker := time.NewTicker(w.intervalo)
	defer ticker.Stop()

	w.log.Info("worker de certificación iniciado", "intervalo", w.intervalo)
	for {
		select {
		case <-ctx.Done():
			w.log.Info("worker de certificación detenido")
			return
		case <-ticker.C:
			w.procesarLote(ctx)
		}
	}
}

func (w *Certificacion) procesarLote(ctx context.Context) {
	pendientes, err := w.ventas.PendientesCertificacion(ctx, 50)
	if err != nil {
		w.log.Error("no se pudieron listar ventas pendientes", "error", err)
		return
	}
	for i := range pendientes {
		if err := w.certificarVenta(ctx, &pendientes[i]); err != nil {
			w.log.Error("certificación fallida", "venta", pendientes[i].ID, "error", err)
		}
	}
}

func (w *Certificacion) certificarVenta(ctx context.Context, v *domain.Venta) error {
	cf, err := w.negocios.ConfiguracionFiscal(ctx, v.NegocioID)
	if err != nil {
		return err
	}

	// El tipo de documento se deriva del régimen CONGELADO al vender, no
	// del actual (ADR-0009): reconstruimos la configuración con ese régimen.
	cfAlVender := *cf
	cfAlVender.Regimen = v.RegimenAlVender
	tipo, err := cfAlVender.TipoDocumentoPara(v.EsCredito)
	if err != nil {
		return w.ventas.MarcarErrorCertificacion(ctx, v.ID, err.Error())
	}

	// NITReceptor: "CF" para consumidor final (sin cliente asociado); si la
	// venta tiene cliente, se usa su NIT real para que el régimen general
	// pueda darle IVA acreditable. ClienteRepo.Crear ya garantiza que NIT
	// nunca queda vacío ("CF" o el NIT real), así que no hace falta un
	// fallback adicional aquí.
	nitReceptor := "CF"
	if v.ClienteID != nil {
		cli, err := w.clientes.PorID(ctx, v.NegocioID, *v.ClienteID)
		if err != nil {
			return err
		}
		nitReceptor = cli.NIT
	}

	sol := fel.SolicitudCertificacion{
		VentaID:      v.ID,
		Tipo:         tipo,
		NITEmisor:    cf.NIT,
		NITReceptor:  nitReceptor,
		Total:        v.Total(),
		FechaEmision: v.CreadaEn,
	}
	for _, it := range v.Items {
		sol.Items = append(sol.Items, fel.ItemDTE{
			Descripcion:    it.Descripcion,
			Cantidad:       it.Cantidad,
			PrecioUnitario: it.PrecioUnitario,
		})
	}

	res, err := w.certificador.Certificar(ctx, sol)
	switch {
	case errors.Is(err, fel.ErrNoDisponible):
		// Transitorio: la venta sigue pendiente y se reintenta en el
		// próximo ciclo. No es un error de la venta.
		return err
	case errors.Is(err, fel.ErrRechazado):
		// Definitivo: requiere corrección (ej. NIT mal digitado). Se marca
		// para que la UI lo muestre — nunca se descarta en silencio.
		return w.ventas.MarcarErrorCertificacion(ctx, v.ID, err.Error())
	case err != nil:
		return err
	}

	dte := &domain.DTE{
		ID:                 uuid.New(),
		VentaID:            v.ID,
		Tipo:               tipo,
		NumeroAutorizacion: res.NumeroAutorizacion,
		Serie:              res.Serie,
		Numero:             res.Numero,
		XML:                res.XML,
		PDFURL:             res.PDFURL,
		CertificadoEn:      res.CertificadoEn,
	}
	if err := w.ventas.MarcarCertificada(ctx, v.ID, dte); err != nil {
		return err
	}
	w.log.Info("venta certificada", "venta", v.ID, "tipo", tipo, "autorizacion", res.NumeroAutorizacion)
	return nil
}
