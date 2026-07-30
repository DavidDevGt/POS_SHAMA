package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func ventaConItemPendiente() *Venta {
	idPendiente := uuid.New()
	return &Venta{
		ID:                  uuid.New(),
		NegocioID:           uuid.New(),
		EstadoCertificacion: CertificacionPendiente,
		RegimenAlVender:     RegimenGeneral,
		Items: []VentaItem{
			{ID: uuid.New(), ProductoID: uuid.New(), Descripcion: "Clavo 2\"", Cantidad: 5, PrecioUnitario: 100, EstadoEntrega: EntregaInmediata},
			{ID: idPendiente, ProductoID: uuid.New(), Descripcion: "Motor 5HP (bajo pedido)", Cantidad: 1, PrecioUnitario: 250000, EstadoEntrega: EntregaPendiente},
		},
		CreadaPor: uuid.New(),
		CreadaEn:  time.Now(),
	}
}

// La factura se emite igual sin importar si un ítem está pendiente de
// abastecimiento (confirmado por el negocio: si piden factura, se da) —
// por eso Total() no distingue estados de entrega.
func TestVentaBajoPedidoTotalIncluyeItemsPendientes(t *testing.T) {
	v := ventaConItemPendiente()
	esperado := Centavos(5*100 + 1*250000)
	if v.Total() != esperado {
		t.Errorf("Total() = %v, esperaba %v — el total no debe excluir ítems pendientes", v.Total(), esperado)
	}
}

func TestTienePendientes(t *testing.T) {
	v := ventaConItemPendiente()
	if !v.TienePendientes() {
		t.Error("una venta con un ítem pendiente_abastecimiento debe reportar TienePendientes() = true")
	}

	// Al marcar el único ítem pendiente como entregado, deja de haber pendientes.
	var idPendiente uuid.UUID
	for _, it := range v.Items {
		if it.EstadoEntrega == EntregaPendiente {
			idPendiente = it.ID
		}
	}
	if _, err := v.MarcarItemEntregado(idPendiente); err != nil {
		t.Fatal(err)
	}
	if v.TienePendientes() {
		t.Error("tras entregar el único ítem pendiente, TienePendientes() debe ser false")
	}
}

func TestMarcarItemEntregado(t *testing.T) {
	t.Run("ítem inexistente", func(t *testing.T) {
		v := ventaConItemPendiente()
		if _, err := v.MarcarItemEntregado(uuid.New()); !errors.Is(err, ErrNoEncontrado) {
			t.Errorf("esperaba ErrNoEncontrado, obtuve %v", err)
		}
	})

	t.Run("ítem que ya estaba entregado no puede volver a entregarse", func(t *testing.T) {
		v := ventaConItemPendiente()
		idInmediato := v.Items[0].ID // ya nació EntregaInmediata
		if _, err := v.MarcarItemEntregado(idInmediato); !errors.Is(err, ErrItemNoPendiente) {
			t.Errorf("esperaba ErrItemNoPendiente, obtuve %v", err)
		}
	})

	t.Run("entregar dos veces el mismo ítem falla la segunda vez", func(t *testing.T) {
		v := ventaConItemPendiente()
		idPendiente := v.Items[1].ID
		if _, err := v.MarcarItemEntregado(idPendiente); err != nil {
			t.Fatalf("primera entrega: %v", err)
		}
		if _, err := v.MarcarItemEntregado(idPendiente); !errors.Is(err, ErrItemNoPendiente) {
			t.Errorf("segunda entrega: esperaba ErrItemNoPendiente, obtuve %v", err)
		}
	})
}
