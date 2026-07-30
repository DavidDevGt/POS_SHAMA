//go:build integration

// Tests de integración: corren contra un PostgreSQL real (no fakes), para
// validar lo que storagetest no puede: las garantías transaccionales reales
// (CHECK de stock, atomicidad de Crear/EntregarItem). Requieren
// TEST_DATABASE_URL apuntando a una base con las migraciones aplicadas —
// ver `make test-integration` en el Makefile de la raíz. No corren con
// `go test ./...` normal (quedan fuera por el build tag), a propósito.
package postgres_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"pos-shama/internal/domain"
	"pos-shama/internal/storage/postgres"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no definida — omite tests de integración (ver `make test-integration`)")
	}
	p, err := postgres.NewPool(context.Background(), url)
	if err != nil {
		t.Fatalf("conectar a la base de prueba: %v", err)
	}
	t.Cleanup(p.Close)
	return p
}

// seedNegocio crea negocio + configuracion_fiscal + usuario + cliente con
// IDs aleatorios, para que cada test corra aislado del resto.
func seedNegocio(t *testing.T, p *pgxpool.Pool, regimen domain.RegimenFiscal) (negocioID, usuarioID, clienteID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	negocioID, usuarioID, clienteID = uuid.New(), uuid.New(), uuid.New()

	_, err := p.Exec(ctx, `INSERT INTO negocio (id, nombre) VALUES ($1, 'Negocio de prueba')`, negocioID)
	if err != nil {
		t.Fatalf("seed negocio: %v", err)
	}
	_, err = p.Exec(ctx, `INSERT INTO configuracion_fiscal (negocio_id, nit, regimen) VALUES ($1, '1234567-8', $2)`, negocioID, regimen)
	if err != nil {
		t.Fatalf("seed configuracion_fiscal: %v", err)
	}
	_, err = p.Exec(ctx, `INSERT INTO usuario (id, negocio_id, nombre, email, rol, hash_clave) VALUES ($1, $2, 'Test', $3, 'admin', 'x')`,
		usuarioID, negocioID, usuarioID.String()+"@test.local")
	if err != nil {
		t.Fatalf("seed usuario: %v", err)
	}
	_, err = p.Exec(ctx, `INSERT INTO cliente (id, negocio_id, nombre, telefono) VALUES ($1, $2, 'Cliente Test', '50255551234')`, clienteID, negocioID)
	if err != nil {
		t.Fatalf("seed cliente: %v", err)
	}
	return negocioID, usuarioID, clienteID
}

func seedProducto(t *testing.T, repo *postgres.ProductoRepo, negocioID uuid.UUID, nombre string, precio domain.Centavos, stock int64) *domain.Producto {
	t.Helper()
	p := &domain.Producto{
		ID: uuid.New(), NegocioID: negocioID, Nombre: nombre,
		PrecioVenta: precio, Stock: stock, Activo: true, CreadoEn: time.Now().UTC(),
	}
	if err := repo.Crear(context.Background(), p); err != nil {
		t.Fatalf("seed producto: %v", err)
	}
	return p
}

func TestIntegration_ProductoRepo_CRUD(t *testing.T) {
	p := testPool(t)
	negocioID, _, _ := seedNegocio(t, p, domain.RegimenGeneral)
	repo := postgres.NewProductoRepo(p)

	prod := seedProducto(t, repo, negocioID, "Cemento 42.5kg", 8500, 10)

	got, err := repo.PorID(context.Background(), negocioID, prod.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Nombre != "Cemento 42.5kg" || got.Stock != 10 {
		t.Errorf("PorID = %+v", got)
	}

	got.Stock = 5
	if err := repo.Actualizar(context.Background(), got); err != nil {
		t.Fatal(err)
	}
	got2, err := repo.PorID(context.Background(), negocioID, prod.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got2.Stock != 5 {
		t.Errorf("stock tras actualizar = %d, esperaba 5", got2.Stock)
	}

	lista, err := repo.Listar(context.Background(), negocioID)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 1 {
		t.Errorf("productos listados = %d, esperaba 1", len(lista))
	}
}

// Regresión directa del comportamiento de ADR-0012: un carrito con un ítem
// en stock y otro sin stock (autorizado bajo pedido) debe descontar SOLO
// el que sale de inmediato.
func TestIntegration_VentaRepo_Crear_DescuentaSoloItemsInmediatos(t *testing.T) {
	p := testPool(t)
	negocioID, usuarioID, clienteID := seedNegocio(t, p, domain.RegimenGeneral)
	productos := postgres.NewProductoRepo(p)
	ventas := postgres.NewVentaRepo(p)

	conStock := seedProducto(t, productos, negocioID, "Clavo", 1500, 5)
	sinStock := seedProducto(t, productos, negocioID, "Motor 5HP", 250000, 0)

	v := &domain.Venta{
		ID: uuid.New(), NegocioID: negocioID, ClienteID: &clienteID,
		Items: []domain.VentaItem{
			{ID: uuid.New(), ProductoID: conStock.ID, Descripcion: conStock.Nombre, Cantidad: 2, PrecioUnitario: conStock.PrecioVenta, EstadoEntrega: domain.EntregaInmediata},
			{ID: uuid.New(), ProductoID: sinStock.ID, Descripcion: sinStock.Nombre, Cantidad: 1, PrecioUnitario: sinStock.PrecioVenta, EstadoEntrega: domain.EntregaPendiente},
		},
		EstadoCertificacion: domain.CertificacionPendiente,
		RegimenAlVender:     domain.RegimenGeneral,
		CreadaPor:           usuarioID,
		CreadaEn:            time.Now().UTC(),
	}
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatalf("crear venta: %v", err)
	}

	gotConStock, err := productos.PorID(context.Background(), negocioID, conStock.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotConStock.Stock != 3 {
		t.Errorf("stock del ítem inmediato = %d, esperaba 3 (5-2)", gotConStock.Stock)
	}
	gotSinStock, err := productos.PorID(context.Background(), negocioID, sinStock.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotSinStock.Stock != 0 {
		t.Errorf("stock del ítem pendiente = %d, esperaba 0 (sin tocar)", gotSinStock.Stock)
	}
}

// Regresión del bug encontrado durante la verificación de ADR-0012:
// entregar un ítem bajo pedido sin stock disponible debía dar 500 genérico
// (violación de CHECK sin traducir); ahora debe ser ErrStockInsuficiente.
func TestIntegration_VentaRepo_EntregarItem_StockInsuficiente(t *testing.T) {
	p := testPool(t)
	negocioID, usuarioID, clienteID := seedNegocio(t, p, domain.RegimenGeneral)
	productos := postgres.NewProductoRepo(p)
	ventas := postgres.NewVentaRepo(p)

	sinStock := seedProducto(t, productos, negocioID, "Bomba de agua", 180000, 0)
	itemID := uuid.New()
	v := &domain.Venta{
		ID: uuid.New(), NegocioID: negocioID, ClienteID: &clienteID,
		Items: []domain.VentaItem{
			{ID: itemID, ProductoID: sinStock.ID, Descripcion: sinStock.Nombre, Cantidad: 1, PrecioUnitario: sinStock.PrecioVenta, EstadoEntrega: domain.EntregaPendiente},
		},
		EstadoCertificacion: domain.CertificacionPendiente,
		RegimenAlVender:     domain.RegimenGeneral,
		CreadaPor:           usuarioID,
		CreadaEn:            time.Now().UTC(),
	}
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatalf("crear venta: %v", err)
	}

	err := ventas.EntregarItem(context.Background(), negocioID, v.ID, itemID)
	if !errors.Is(err, domain.ErrStockInsuficiente) {
		t.Fatalf("esperaba domain.ErrStockInsuficiente, obtuve %v", err)
	}

	// Ahora sí hay stock: debe entregarse y descontar.
	sinStock.Stock = 1
	if err := productos.Actualizar(context.Background(), sinStock); err != nil {
		t.Fatal(err)
	}
	if err := ventas.EntregarItem(context.Background(), negocioID, v.ID, itemID); err != nil {
		t.Fatalf("entregar con stock disponible: %v", err)
	}
	got, err := productos.PorID(context.Background(), negocioID, sinStock.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Stock != 0 {
		t.Errorf("stock final = %d, esperaba 0", got.Stock)
	}

	venta, err := ventas.PorID(context.Background(), negocioID, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if venta.TienePendientes() {
		t.Error("el ítem debía quedar entregado")
	}

	// Entregar de nuevo debe fallar: ya no está pendiente.
	if err := ventas.EntregarItem(context.Background(), negocioID, v.ID, itemID); !errors.Is(err, domain.ErrItemNoPendiente) {
		t.Errorf("segunda entrega: esperaba ErrItemNoPendiente, obtuve %v", err)
	}
}

func TestIntegration_VentaRepo_RegistrarPagoYSaldoDerivado(t *testing.T) {
	p := testPool(t)
	negocioID, usuarioID, clienteID := seedNegocio(t, p, domain.RegimenGeneral)
	productos := postgres.NewProductoRepo(p)
	ventas := postgres.NewVentaRepo(p)

	prod := seedProducto(t, productos, negocioID, "Lámina", 12000, 10)
	v := &domain.Venta{
		ID: uuid.New(), NegocioID: negocioID, ClienteID: &clienteID, EsCredito: true,
		Items: []domain.VentaItem{
			{ID: uuid.New(), ProductoID: prod.ID, Descripcion: prod.Nombre, Cantidad: 4, PrecioUnitario: prod.PrecioVenta, EstadoEntrega: domain.EntregaInmediata},
		},
		EstadoCertificacion: domain.CertificacionPendiente,
		RegimenAlVender:     domain.RegimenGeneral,
		CreadaPor:           usuarioID,
		CreadaEn:            time.Now().UTC(),
	}
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatal(err)
	}

	if err := ventas.RegistrarPago(context.Background(), &domain.Pago{
		ID: uuid.New(), VentaID: v.ID, Metodo: domain.PagoAbonoFiado, Monto: 20000, RecibidoPor: usuarioID, RecibidoEn: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	got, err := ventas.PorID(context.Background(), negocioID, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total() != 48000 {
		t.Errorf("total = %v, esperaba 48000", got.Total())
	}
	if got.SaldoPendiente() != 28000 {
		t.Errorf("saldo = %v, esperaba 28000", got.SaldoPendiente())
	}
}

func TestIntegration_ClienteRepo_CrearYListar(t *testing.T) {
	p := testPool(t)
	// seedNegocio ya inserta un cliente ("Cliente Test").
	negocioID, _, _ := seedNegocio(t, p, domain.RegimenGeneral)
	otroNegocio, _, _ := seedNegocio(t, p, domain.RegimenGeneral)
	repo := postgres.NewClienteRepo(p)

	// NIT vacío → "CF", normalizado sobre el puntero recibido.
	sinNIT := &domain.Cliente{
		ID: uuid.New(), NegocioID: negocioID, Nombre: "Abarrotería El Sol",
		Telefono: "50255550000", CreadoEn: time.Now().UTC(),
	}
	if err := repo.Crear(context.Background(), sinNIT); err != nil {
		t.Fatal(err)
	}
	if sinNIT.NIT != "CF" {
		t.Errorf("NIT tras crear sin NIT = %q, esperaba \"CF\"", sinNIT.NIT)
	}

	conNIT := &domain.Cliente{
		ID: uuid.New(), NegocioID: negocioID, Nombre: "Zapatería Luna",
		NIT: "1234567-8", CreadoEn: time.Now().UTC(),
	}
	if err := repo.Crear(context.Background(), conNIT); err != nil {
		t.Fatal(err)
	}
	// Cliente de OTRO negocio: no debe aparecer en el listado del primero.
	if err := repo.Crear(context.Background(), &domain.Cliente{
		ID: uuid.New(), NegocioID: otroNegocio, Nombre: "AAA No Debe Salir", CreadoEn: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	lista, err := repo.Listar(context.Background(), negocioID)
	if err != nil {
		t.Fatal(err)
	}
	// El seed + los dos creados = 3, ordenados por nombre y scoped al negocio.
	if len(lista) != 3 {
		t.Fatalf("clientes listados = %d, esperaba 3", len(lista))
	}
	if lista[0].Nombre != "Abarrotería El Sol" {
		t.Errorf("primer cliente = %q, esperaba orden por nombre", lista[0].Nombre)
	}
	if lista[0].NIT != "CF" {
		t.Errorf("NIT persistido = %q, esperaba \"CF\"", lista[0].NIT)
	}
}

func TestIntegration_VentaRepo_Listar(t *testing.T) {
	p := testPool(t)
	negocioID, usuarioID, clienteID := seedNegocio(t, p, domain.RegimenGeneral)
	productos := postgres.NewProductoRepo(p)
	ventas := postgres.NewVentaRepo(p)

	conStock := seedProducto(t, productos, negocioID, "Lámina", 12000, 10)
	sinStock := seedProducto(t, productos, negocioID, "Motor 5HP", 250000, 0)

	v := &domain.Venta{
		ID: uuid.New(), NegocioID: negocioID, ClienteID: &clienteID, EsCredito: true,
		Items: []domain.VentaItem{
			{ID: uuid.New(), ProductoID: conStock.ID, Descripcion: conStock.Nombre, Cantidad: 4, PrecioUnitario: conStock.PrecioVenta, EstadoEntrega: domain.EntregaInmediata},
			{ID: uuid.New(), ProductoID: sinStock.ID, Descripcion: sinStock.Nombre, Cantidad: 1, PrecioUnitario: sinStock.PrecioVenta, EstadoEntrega: domain.EntregaPendiente},
		},
		EstadoCertificacion: domain.CertificacionPendiente,
		RegimenAlVender:     domain.RegimenGeneral,
		CreadaPor:           usuarioID,
		CreadaEn:            time.Now().UTC(),
	}
	if err := ventas.Crear(context.Background(), v); err != nil {
		t.Fatal(err)
	}
	if err := ventas.RegistrarPago(context.Background(), &domain.Pago{
		ID: uuid.New(), VentaID: v.ID, Metodo: domain.PagoAbonoFiado, Monto: 20000, RecibidoPor: usuarioID, RecibidoEn: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	lista, err := ventas.Listar(context.Background(), negocioID)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 1 {
		t.Fatalf("ventas listadas = %d, esperaba 1", len(lista))
	}
	got := lista[0]
	total := domain.Centavos(4*12000 + 1*250000)
	if got.TotalCent != total {
		t.Errorf("total = %d, esperaba %d", got.TotalCent, total)
	}
	if got.SaldoPendienteCent != total-20000 {
		t.Errorf("saldo = %d, esperaba %d", got.SaldoPendienteCent, total-20000)
	}
	if !got.TienePendientes {
		t.Error("tiene_pendientes debía ser true (hay un ítem bajo pedido)")
	}
	if !got.EsCredito {
		t.Error("es_credito debía ser true")
	}
}

func TestIntegration_CotizacionRepo_Listar(t *testing.T) {
	p := testPool(t)
	negocioID, usuarioID, clienteID := seedNegocio(t, p, domain.RegimenGeneral)
	productos := postgres.NewProductoRepo(p)
	cotizaciones := postgres.NewCotizacionRepo(p)

	prod := seedProducto(t, productos, negocioID, "Arena m3", 15000, 20)
	crear := func(creadaEn time.Time, cantidad int64) uuid.UUID {
		c := &domain.Cotizacion{
			ID: uuid.New(), NegocioID: negocioID, ClienteID: clienteID,
			Estado: domain.CotizacionDraft,
			Items: []domain.CotizacionItem{
				{ID: uuid.New(), ProductoID: prod.ID, Descripcion: prod.Nombre, Cantidad: cantidad, PrecioUnitario: prod.PrecioVenta},
			},
			FechaExpiracion: creadaEn.Add(48 * time.Hour),
			CreadaPor:       usuarioID,
			CreadaEn:        creadaEn,
		}
		if err := cotizaciones.Crear(context.Background(), c); err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	ahora := time.Now().UTC()
	crear(ahora.Add(-time.Hour), 1) // más antigua
	recienteID := crear(ahora, 3)   // más reciente

	lista, err := cotizaciones.Listar(context.Background(), negocioID)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 2 {
		t.Fatalf("cotizaciones listadas = %d, esperaba 2", len(lista))
	}
	// Más recientes primero.
	if lista[0].ID != recienteID {
		t.Errorf("primera cotización = %s, esperaba la más reciente %s", lista[0].ID, recienteID)
	}
	if len(lista[0].Items) != 1 || lista[0].Items[0].Cantidad != 3 {
		t.Errorf("items de la más reciente = %+v", lista[0].Items)
	}
}

func TestIntegration_CotizacionRepo_CrearPorIDGuardar(t *testing.T) {
	p := testPool(t)
	negocioID, usuarioID, clienteID := seedNegocio(t, p, domain.RegimenGeneral)
	productos := postgres.NewProductoRepo(p)
	cotizaciones := postgres.NewCotizacionRepo(p)

	prod := seedProducto(t, productos, negocioID, "Arena m3", 15000, 20)
	c := &domain.Cotizacion{
		ID: uuid.New(), NegocioID: negocioID, ClienteID: clienteID,
		Estado: domain.CotizacionDraft,
		Items: []domain.CotizacionItem{
			{ID: uuid.New(), ProductoID: prod.ID, Descripcion: prod.Nombre, Cantidad: 2, PrecioUnitario: prod.PrecioVenta},
		},
		FechaExpiracion: time.Now().Add(48 * time.Hour),
		CreadaPor:       usuarioID,
		CreadaEn:        time.Now().UTC(),
	}
	if err := cotizaciones.Crear(context.Background(), c); err != nil {
		t.Fatal(err)
	}

	if err := c.Enviar(time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := cotizaciones.Guardar(context.Background(), c); err != nil {
		t.Fatal(err)
	}

	got, err := cotizaciones.PorID(context.Background(), negocioID, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Estado != domain.CotizacionSent {
		t.Errorf("estado = %s, esperaba %s", got.Estado, domain.CotizacionSent)
	}
	if len(got.Items) != 1 || got.Items[0].Cantidad != 2 {
		t.Errorf("items = %+v", got.Items)
	}
}

// TestIntegration_VentaRepo_Crear_NoSobreventaBajoConcurrencia ejercita el
// CHECK (stock >= 0) de la tabla producto bajo transacciones concurrentes
// reales (no fakes): dispara N ventas de 1 unidad contra un producto con
// stock limitado y comprueba que exactamente `stock` tienen éxito. Las que
// fallan lo hacen con el error crudo de Postgres por violar el CHECK —no
// domain.ErrStockInsuficiente— porque VentaRepo.Crear deliberadamente no
// pre-valida stock (ver comentario en venta_repo.go): solo se verifica que
// fallen, no con qué error puntual.
func TestIntegration_VentaRepo_Crear_NoSobreventaBajoConcurrencia(t *testing.T) {
	p := testPool(t)
	negocioID, usuarioID, _ := seedNegocio(t, p, domain.RegimenGeneral)
	productos := postgres.NewProductoRepo(p)
	ventas := postgres.NewVentaRepo(p)

	const stockInicial = 10
	prod := seedProducto(t, productos, negocioID, "Clavo", 1500, stockInicial)

	const intentos = 30
	var exitos int64
	var wg sync.WaitGroup
	wg.Add(intentos)
	for i := 0; i < intentos; i++ {
		go func() {
			defer wg.Done()
			v := &domain.Venta{
				ID: uuid.New(), NegocioID: negocioID,
				Items: []domain.VentaItem{
					{ID: uuid.New(), ProductoID: prod.ID, Cantidad: 1, PrecioUnitario: 1500, EstadoEntrega: domain.EntregaInmediata},
				},
				EstadoCertificacion: domain.CertificacionPendiente,
				RegimenAlVender:     domain.RegimenGeneral,
				CreadaPor:           usuarioID,
				CreadaEn:            time.Now().UTC(),
			}
			if err := ventas.Crear(context.Background(), v); err == nil {
				atomic.AddInt64(&exitos, 1)
			}
		}()
	}
	wg.Wait()

	if exitos != stockInicial {
		t.Errorf("ventas exitosas = %d, esperaba exactamente %d (stock inicial)", exitos, stockInicial)
	}

	final, err := productos.PorID(context.Background(), negocioID, prod.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Stock != 0 {
		t.Errorf("stock final = %d, esperaba 0", final.Stock)
	}
}
