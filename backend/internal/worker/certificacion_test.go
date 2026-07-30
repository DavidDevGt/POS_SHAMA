package worker

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"pos-shama/internal/domain"
	felmock "pos-shama/internal/fel/mock"
	"pos-shama/internal/storage/storagetest"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func ventaPendiente(negocioID uuid.UUID, regimenAlVender domain.RegimenFiscal, esCredito bool) *domain.Venta {
	return &domain.Venta{
		ID:        uuid.New(),
		NegocioID: negocioID,
		EsCredito: esCredito,
		Items: []domain.VentaItem{
			{ID: uuid.New(), ProductoID: uuid.New(), Descripcion: "Cemento", Cantidad: 2, PrecioUnitario: 8500, EstadoEntrega: domain.EntregaInmediata},
		},
		EstadoCertificacion: domain.CertificacionPendiente,
		RegimenAlVender:     regimenAlVender,
		CreadaEn:            time.Now(),
	}
}

func TestProcesarLote_CertificaVentaPendiente(t *testing.T) {
	negocioID := uuid.New()
	ventas := storagetest.NewVentaRepo()
	negocios := storagetest.NewNegocioRepo(domain.ConfiguracionFiscal{NegocioID: negocioID, NIT: "123", Regimen: domain.RegimenGeneral})

	v := ventaPendiente(negocioID, domain.RegimenGeneral, false)
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatal(err)
	}

	w := NewCertificacion(ventas, negocios, felmock.New(), time.Hour, discardLogger())
	w.procesarLote(context.Background())

	got, err := ventas.PorID(context.Background(), negocioID, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.EstadoCertificacion != domain.CertificacionEmitida {
		t.Fatalf("estado = %s, esperaba %s", got.EstadoCertificacion, domain.CertificacionEmitida)
	}
	dte, ok := ventas.DTE(v.ID)
	if !ok {
		t.Fatal("se esperaba un DTE emitido")
	}
	if dte.Tipo != domain.DTEFactura {
		t.Errorf("tipo = %s, esperaba %s (general, contado)", dte.Tipo, domain.DTEFactura)
	}
}

func TestProcesarLote_FiadoEmiteFCAM(t *testing.T) {
	negocioID := uuid.New()
	ventas := storagetest.NewVentaRepo()
	negocios := storagetest.NewNegocioRepo(domain.ConfiguracionFiscal{NegocioID: negocioID, NIT: "123", Regimen: domain.RegimenGeneral})

	v := ventaPendiente(negocioID, domain.RegimenGeneral, true) // fiado
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatal(err)
	}

	w := NewCertificacion(ventas, negocios, felmock.New(), time.Hour, discardLogger())
	w.procesarLote(context.Background())

	dte, ok := ventas.DTE(v.ID)
	if !ok {
		t.Fatal("se esperaba un DTE emitido")
	}
	if dte.Tipo != domain.DTEFacturaCambiaria {
		t.Errorf("tipo = %s, esperaba %s (fiado bajo régimen general)", dte.Tipo, domain.DTEFacturaCambiaria)
	}
}

// El worker debe certificar aunque la venta tenga ítems bajo pedido sin
// entregar — el negocio confirmó que la factura no espera a la entrega
// física (ADR-0012).
func TestProcesarLote_CertificaConItemsPendientes(t *testing.T) {
	negocioID := uuid.New()
	ventas := storagetest.NewVentaRepo()
	negocios := storagetest.NewNegocioRepo(domain.ConfiguracionFiscal{NegocioID: negocioID, NIT: "123", Regimen: domain.RegimenGeneral})

	v := ventaPendiente(negocioID, domain.RegimenGeneral, false)
	v.Items = append(v.Items, domain.VentaItem{
		ID: uuid.New(), ProductoID: uuid.New(), Descripcion: "Motor 5HP",
		Cantidad: 1, PrecioUnitario: 250000, EstadoEntrega: domain.EntregaPendiente,
	})
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatal(err)
	}

	w := NewCertificacion(ventas, negocios, felmock.New(), time.Hour, discardLogger())
	w.procesarLote(context.Background())

	got, _ := ventas.PorID(context.Background(), negocioID, v.ID)
	if got.EstadoCertificacion != domain.CertificacionEmitida {
		t.Errorf("estado = %s, esperaba certificada pese al ítem pendiente", got.EstadoCertificacion)
	}
	if !got.TienePendientes() {
		t.Error("el ítem bajo pedido no debía verse afectado por la certificación")
	}
}

func TestProcesarLote_RegimenCongeladoAlVender(t *testing.T) {
	negocioID := uuid.New()
	ventas := storagetest.NewVentaRepo()
	negocios := storagetest.NewNegocioRepo(domain.ConfiguracionFiscal{NegocioID: negocioID, NIT: "123", Regimen: domain.RegimenGeneral})

	// La venta se hizo bajo régimen general (crédito -> FCAM), pero el
	// negocio YA cambió a pequeño contribuyente antes de certificar.
	v := ventaPendiente(negocioID, domain.RegimenGeneral, true)
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	negocios.Set(domain.ConfiguracionFiscal{NegocioID: negocioID, NIT: "123", Regimen: domain.RegimenPequenoContribuyente})

	w := NewCertificacion(ventas, negocios, felmock.New(), time.Hour, discardLogger())
	w.procesarLote(context.Background())

	dte, ok := ventas.DTE(v.ID)
	if !ok {
		t.Fatal("se esperaba un DTE emitido")
	}
	if dte.Tipo != domain.DTEFacturaCambiaria {
		t.Errorf("tipo = %s, esperaba %s — debe usar el régimen vigente AL VENDER, no el actual (ADR-0009/0011)",
			dte.Tipo, domain.DTEFacturaCambiaria)
	}
}

func TestProcesarLote_CertificadorNoDisponibleDejaVentaPendiente(t *testing.T) {
	negocioID := uuid.New()
	ventas := storagetest.NewVentaRepo()
	negocios := storagetest.NewNegocioRepo(domain.ConfiguracionFiscal{NegocioID: negocioID, NIT: "123", Regimen: domain.RegimenGeneral})

	v := ventaPendiente(negocioID, domain.RegimenGeneral, false)
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatal(err)
	}

	cert := felmock.New()
	cert.FallarSiguiente = true // simula caída transitoria del certificador
	w := NewCertificacion(ventas, negocios, cert, time.Hour, discardLogger())
	w.procesarLote(context.Background())

	got, _ := ventas.PorID(context.Background(), negocioID, v.ID)
	if got.EstadoCertificacion != domain.CertificacionPendiente {
		t.Errorf("estado = %s, esperaba que siguiera %s para reintentar en el próximo ciclo",
			got.EstadoCertificacion, domain.CertificacionPendiente)
	}
}

func TestProcesarLote_RegimenDesconocidoMarcaError(t *testing.T) {
	negocioID := uuid.New()
	ventas := storagetest.NewVentaRepo()
	negocios := storagetest.NewNegocioRepo(domain.ConfiguracionFiscal{NegocioID: negocioID, NIT: "123", Regimen: "invalido"})

	v := ventaPendiente(negocioID, "invalido", false)
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatal(err)
	}

	w := NewCertificacion(ventas, negocios, felmock.New(), time.Hour, discardLogger())
	w.procesarLote(context.Background())

	got, _ := ventas.PorID(context.Background(), negocioID, v.ID)
	if got.EstadoCertificacion != domain.CertificacionError {
		t.Errorf("estado = %s, esperaba %s", got.EstadoCertificacion, domain.CertificacionError)
	}
}
