package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func ventaDePrueba() *Venta {
	return &Venta{
		ID:                  uuid.New(),
		NegocioID:           uuid.New(),
		EsCredito:           true,
		EstadoCertificacion: CertificacionPendiente,
		RegimenAlVender:     RegimenGeneral,
		Items: []VentaItem{
			{ID: uuid.New(), ProductoID: uuid.New(), Descripcion: "Lámina 12ft", Cantidad: 4, PrecioUnitario: 12000},
		},
		CreadaPor: uuid.New(),
		CreadaEn:  time.Now(),
	}
}

// El saldo es derivado, nunca almacenado (ADR-0010).
func TestSaldoDerivadoDeFiado(t *testing.T) {
	v := ventaDePrueba() // total = 48000

	if v.Total() != 48000 {
		t.Fatalf("total = %d, esperaba 48000", v.Total())
	}
	if v.SaldoPendiente() != 48000 || v.Saldada() {
		t.Fatal("una venta sin pagos debe deber su total completo")
	}

	abono := func(monto Centavos) error {
		return v.RegistrarPago(Pago{ID: uuid.New(), Metodo: PagoAbonoFiado, Monto: monto, RecibidoPor: uuid.New(), RecibidoEn: time.Now()})
	}

	if err := abono(20000); err != nil {
		t.Fatalf("primer abono: %v", err)
	}
	if v.SaldoPendiente() != 28000 {
		t.Errorf("saldo tras primer abono = %d, esperaba 28000", v.SaldoPendiente())
	}

	if err := abono(30000); !errors.Is(err, ErrPagoExcedeSaldo) {
		t.Errorf("sobrepago: esperaba ErrPagoExcedeSaldo, obtuve %v", err)
	}

	if err := abono(28000); err != nil {
		t.Fatalf("abono final: %v", err)
	}
	if !v.Saldada() || v.SaldoPendiente() != 0 {
		t.Error("la venta debía quedar saldada en 0")
	}
}

func TestRegistrarPagoValidaMonto(t *testing.T) {
	v := ventaDePrueba()
	err := v.RegistrarPago(Pago{ID: uuid.New(), Metodo: PagoEfectivo, Monto: 0})
	if !errors.Is(err, ErrMontoInvalido) {
		t.Errorf("monto cero: esperaba ErrMontoInvalido, obtuve %v", err)
	}
	err = v.RegistrarPago(Pago{ID: uuid.New(), Metodo: PagoEfectivo, Monto: -100})
	if !errors.Is(err, ErrMontoInvalido) {
		t.Errorf("monto negativo: esperaba ErrMontoInvalido, obtuve %v", err)
	}
}
