package domain

import (
	"testing"

	"github.com/google/uuid"
)

// FuzzRegistrarPago prueba el invariante de dinero más importante del
// sistema bajo secuencias arbitrarias de pagos: SaldoPendiente() nunca debe
// salir de [0, Total()], y ningún pago rechazado debe alterar el saldo.
// El fuzzing de overflow de int64 queda fuera de alcance a propósito (money-
// as-int64-cents es una decisión de diseño ya aceptada, no algo que este
// invariante deba endurecer) — de ahí el clamp a un tope realista.
func FuzzRegistrarPago(f *testing.F) {
	f.Add(int64(48000), int64(20000), int64(28000)) // TestSaldoDerivadoDeFiado
	f.Add(int64(100), int64(50), int64(60))
	f.Add(int64(0), int64(1), int64(-1))

	f.Fuzz(func(t *testing.T, totalCent, pago1, pago2 int64) {
		const tope = 1_000_000_000_00 // Q1,000,000,000.00
		clampNoNegativo := func(n int64) int64 {
			if n < 0 {
				n = -n
			}
			return n % tope
		}
		totalCent = clampNoNegativo(totalCent)

		v := &Venta{
			ID:    uuid.New(),
			Items: []VentaItem{{ID: uuid.New(), Cantidad: 1, PrecioUnitario: Centavos(totalCent)}},
		}

		for _, montoRaw := range []int64{pago1, pago2} {
			monto := montoRaw % tope // permite negativos/cero: son inputs válidos para probar el rechazo
			saldoAntes := v.SaldoPendiente()
			err := v.RegistrarPago(Pago{ID: uuid.New(), Monto: Centavos(monto)})
			if err == nil {
				if v.SaldoPendiente() < 0 {
					t.Fatalf("saldo negativo tras pago aceptado: %v (monto=%d)", v.SaldoPendiente(), monto)
				}
				if v.TotalPagado() > v.Total() {
					t.Fatalf("pagado (%v) superó el total (%v)", v.TotalPagado(), v.Total())
				}
				continue
			}
			if v.SaldoPendiente() != saldoAntes {
				t.Fatalf("pago rechazado (%v) alteró el saldo: %v -> %v", err, saldoAntes, v.SaldoPendiente())
			}
		}

		if v.SaldoPendiente() < 0 || v.SaldoPendiente() > v.Total() {
			t.Fatalf("invariante violada: SaldoPendiente()=%v fuera de [0, Total()=%v]", v.SaldoPendiente(), v.Total())
		}
	})
}
