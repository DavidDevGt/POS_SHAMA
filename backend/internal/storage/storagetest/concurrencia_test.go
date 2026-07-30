package storagetest

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"pos-shama/internal/domain"
)

// La invariante más crítica de un POS: bajo ventas concurrentes del mismo
// producto, nunca se vende más de lo que hay en existencia. ProductoRepo.
// descontar hace el check-and-decrement bajo su propio mutex; este test
// demuestra que esa invariante se sostiene bajo goroutines reales
// (correr con -race).
func TestVentaRepo_Crear_NoSobreventaBajoConcurrencia(t *testing.T) {
	negocioID := uuid.New()
	productoID := uuid.New()
	productos := NewProductoRepo(domain.Producto{
		ID: productoID, NegocioID: negocioID, Nombre: "Clavo", Stock: 10, Activo: true,
	})

	ventas := NewVentaRepo()
	ventas.Productos = productos

	const intentos = 50
	var exitos int64
	var wg sync.WaitGroup
	wg.Add(intentos)
	for i := 0; i < intentos; i++ {
		go func() {
			defer wg.Done()
			v := &domain.Venta{
				ID: uuid.New(), NegocioID: negocioID,
				Items: []domain.VentaItem{
					{ID: uuid.New(), ProductoID: productoID, Cantidad: 1, PrecioUnitario: 100, EstadoEntrega: domain.EntregaInmediata},
				},
			}
			if err := ventas.Crear(context.Background(), v); err == nil {
				atomic.AddInt64(&exitos, 1)
			}
		}()
	}
	wg.Wait()

	if exitos != 10 {
		t.Errorf("ventas exitosas = %d, esperaba exactamente 10 (stock inicial)", exitos)
	}
	if stock := productos.Stock(productoID); stock != 0 {
		t.Errorf("stock final = %d, esperaba 0", stock)
	}
}

// Mismo invariante para EntregarItem: varias ventas bajo pedido compitiendo
// por el mismo producto cuando llega stock limitado.
func TestVentaRepo_EntregarItem_NoSobreventaBajoConcurrencia(t *testing.T) {
	negocioID := uuid.New()
	productoID := uuid.New()
	productos := NewProductoRepo(domain.Producto{
		ID: productoID, NegocioID: negocioID, Nombre: "Motor 5HP", Stock: 3, Activo: true,
	})

	ventas := NewVentaRepo()
	ventas.Productos = productos

	const pendientes = 10
	type par struct{ ventaID, itemID uuid.UUID }
	pares := make([]par, pendientes)
	for i := 0; i < pendientes; i++ {
		v := &domain.Venta{
			ID: uuid.New(), NegocioID: negocioID,
			Items: []domain.VentaItem{
				{ID: uuid.New(), ProductoID: productoID, Cantidad: 1, PrecioUnitario: 250000, EstadoEntrega: domain.EntregaPendiente},
			},
		}
		if err := ventas.Crear(context.Background(), v); err != nil {
			t.Fatalf("crear venta pendiente %d: %v", i, err)
		}
		pares[i] = par{v.ID, v.Items[0].ID}
	}

	var exitos int64
	var wg sync.WaitGroup
	wg.Add(len(pares))
	for _, p := range pares {
		p := p
		go func() {
			defer wg.Done()
			if err := ventas.EntregarItem(context.Background(), negocioID, p.ventaID, p.itemID); err == nil {
				atomic.AddInt64(&exitos, 1)
			}
		}()
	}
	wg.Wait()

	if exitos != 3 {
		t.Errorf("entregas exitosas = %d, esperaba exactamente 3 (stock disponible)", exitos)
	}
	if stock := productos.Stock(productoID); stock != 0 {
		t.Errorf("stock final = %d, esperaba 0", stock)
	}
}
