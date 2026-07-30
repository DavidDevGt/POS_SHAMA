package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"pos-shama/internal/app"
	"pos-shama/internal/domain"
	"pos-shama/internal/storage/storagetest"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	m.Run()
}

var (
	negocioIDTest = uuid.New()
	usuarioIDTest = uuid.New()
	clienteIDTest = uuid.New()
)

// entorno agrupa el router y las fakes subyacentes, para poder sembrar
// datos (productos, stock) antes de golpear la API por HTTP.
type entorno struct {
	router    http.Handler
	productos *storagetest.ProductoRepo
	clientes  *storagetest.ClienteRepo
	ventas    *storagetest.VentaRepo
}

func nuevoEntorno(regimen domain.RegimenFiscal) *entorno {
	productos := storagetest.NewProductoRepo()
	clientes := storagetest.NewClienteRepo()
	ventas := storagetest.NewVentaRepo()
	ventas.Productos = productos
	cotizaciones := storagetest.NewCotizacionRepo()
	negocios := storagetest.NewNegocioRepo(domain.ConfiguracionFiscal{
		NegocioID: negocioIDTest, NIT: "1234567-8", Regimen: regimen,
	})
	svc := app.NewService(productos, clientes, cotizaciones, ventas, negocios)

	router := NewRouter(Deps{
		Service:      svc,
		Productos:    productos,
		Clientes:     clientes,
		Cotizaciones: cotizaciones,
		Ventas:       ventas,
		Log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		Env:          "development",
	})
	return &entorno{router: router, productos: productos, clientes: clientes, ventas: ventas}
}

func (e *entorno) do(t *testing.T, method, path string, body any, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Negocio-ID", negocioIDTest.String())
	req.Header.Set("X-Usuario-ID", usuarioIDTest.String())
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("decodificar respuesta: %v — body: %s", err, w.Body.String())
	}
	return out
}

func TestHealthz(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	w := e.do(t, http.MethodGet, "/healthz", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, esperaba 200", w.Code)
	}
}

func TestAutenticacionStub(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)

	t.Run("sin X-Usuario-ID responde 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/productos", nil)
		req.Header.Set("X-Negocio-ID", negocioIDTest.String())
		w := httptest.NewRecorder()
		e.router.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, esperaba 401", w.Code)
		}
	})

	t.Run("sin X-Negocio-ID responde 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/productos", nil)
		req.Header.Set("X-Usuario-ID", usuarioIDTest.String())
		w := httptest.NewRecorder()
		e.router.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("status = %d, esperaba 400", w.Code)
		}
	})
}

func TestCrearYListarProductos(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)

	w := e.do(t, http.MethodPost, "/api/v1/productos", map[string]any{
		"nombre": "Cemento 42.5kg", "precio_venta_cent": 8500, "stock": 20,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("crear producto: status = %d, body = %s", w.Code, w.Body.String())
	}
	creado := decode[domain.Producto](t, w)
	if creado.Nombre != "Cemento 42.5kg" {
		t.Errorf("nombre = %q", creado.Nombre)
	}

	w = e.do(t, http.MethodGet, "/api/v1/productos", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listar productos: status = %d", w.Code)
	}
	var lista struct {
		Productos []domain.Producto `json:"productos"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &lista); err != nil {
		t.Fatal(err)
	}
	if len(lista.Productos) != 1 {
		t.Fatalf("productos listados = %d, esperaba 1", len(lista.Productos))
	}
}

func TestCrearProducto_ValidacionRechazaPrecioCero(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	w := e.do(t, http.MethodPost, "/api/v1/productos", map[string]any{
		"nombre": "Gratis", "precio_venta_cent": 0,
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, esperaba 400 por precio_venta_cent inválido", w.Code)
	}
}

// TestCrearProducto_NombreSoloEspaciosRechazado prueba específicamente el
// gap que los tags de Gin no cubren: "required" acepta cualquier string no
// vacío, incluyendo uno de solo espacios. Solo Producto.Validar() (llamado
// vía app.Service.CrearProducto) lo rechaza — este test demuestra que el
// cableado httpapi→app→domain realmente cierra ese hueco.
func TestCrearProducto_NombreSoloEspaciosRechazado(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	w := e.do(t, http.MethodPost, "/api/v1/productos", map[string]any{
		"nombre": "   ", "precio_venta_cent": 100,
	})
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, esperaba 422 por nombre solo espacios, body = %s", w.Code, w.Body.String())
	}
}

func TestCrearCliente_NombreSoloEspaciosRechazado(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	w := e.do(t, http.MethodPost, "/api/v1/clientes", map[string]any{
		"nombre": "   ",
	})
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, esperaba 422 por nombre solo espacios, body = %s", w.Code, w.Body.String())
	}
}

func crearProducto(t *testing.T, e *entorno, nombre string, precio domain.Centavos, stock int64) uuid.UUID {
	t.Helper()
	w := e.do(t, http.MethodPost, "/api/v1/productos", map[string]any{
		"nombre": nombre, "precio_venta_cent": precio, "stock": stock,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("crear producto %q: status = %d, body = %s", nombre, w.Code, w.Body.String())
	}
	return decode[domain.Producto](t, w).ID
}

type ventaResp struct {
	Venta struct {
		ID    uuid.UUID `json:"ID"`
		Items []struct {
			ID            uuid.UUID `json:"ID"`
			EstadoEntrega string    `json:"EstadoEntrega"`
		} `json:"Items"`
	} `json:"venta"`
	TotalCent      int64 `json:"total_cent"`
	SaldoCent      int64 `json:"saldo_pendiente_cent"`
	TienePendiente bool  `json:"tiene_pendientes"`
}

func TestCrearVenta_CarritoMixtoBajoPedido(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	conStock := crearProducto(t, e, "Clavo", 1500, 5)
	sinStock := crearProducto(t, e, "Motor 5HP", 250000, 0)

	// Sin permitir_pedido: debe rechazarse con 409, no 500 (ADR-0012).
	w := e.do(t, http.MethodPost, "/api/v1/ventas", map[string]any{
		"cliente_id": clienteIDTest,
		"items": []map[string]any{
			{"producto_id": conStock, "cantidad": 2},
			{"producto_id": sinStock, "cantidad": 1},
		},
	})
	if w.Code != http.StatusConflict {
		t.Fatalf("sin permitir_pedido: status = %d, body = %s", w.Code, w.Body.String())
	}

	// Con permitir_pedido: se acepta con un ítem pendiente.
	w = e.do(t, http.MethodPost, "/api/v1/ventas", map[string]any{
		"cliente_id":      clienteIDTest,
		"permitir_pedido": true,
		"items": []map[string]any{
			{"producto_id": conStock, "cantidad": 2},
			{"producto_id": sinStock, "cantidad": 1},
		},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("con permitir_pedido: status = %d, body = %s", w.Code, w.Body.String())
	}
	resp := decode[ventaResp](t, w)
	if !resp.TienePendiente {
		t.Error("tiene_pendientes debía ser true")
	}
	if resp.TotalCent != 2*1500+250000 {
		t.Errorf("total_cent = %d", resp.TotalCent)
	}
}

func TestFlujoCotizacionAVentaFiadoYAbono(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	prodID := crearProducto(t, e, "Lámina", 12000, 10)

	w := e.do(t, http.MethodPost, "/api/v1/cotizaciones", map[string]any{
		"cliente_id": clienteIDTest,
		"items":      []map[string]any{{"producto_id": prodID, "cantidad": 4}},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("crear cotización: status = %d, body = %s", w.Code, w.Body.String())
	}
	cot := decode[domain.Cotizacion](t, w)

	w = e.do(t, http.MethodPost, "/api/v1/cotizaciones/"+cot.ID.String()+"/enviar", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("enviar: status = %d", w.Code)
	}
	w = e.do(t, http.MethodPost, "/api/v1/cotizaciones/"+cot.ID.String()+"/aceptar", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("aceptar: status = %d", w.Code)
	}

	w = e.do(t, http.MethodPost, "/api/v1/cotizaciones/"+cot.ID.String()+"/convertir", map[string]any{"es_credito": true})
	if w.Code != http.StatusCreated {
		t.Fatalf("convertir: status = %d, body = %s", w.Code, w.Body.String())
	}
	venta := decode[ventaResp](t, w)
	if venta.SaldoCent != 48000 {
		t.Fatalf("saldo inicial = %d, esperaba 48000", venta.SaldoCent)
	}

	w = e.do(t, http.MethodPost, "/api/v1/ventas/"+venta.Venta.ID.String()+"/pagos", map[string]any{
		"metodo": "abono_fiado", "monto_cent": 20000,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("abono: status = %d, body = %s", w.Code, w.Body.String())
	}
	tras := decode[ventaResp](t, w)
	if tras.SaldoCent != 28000 {
		t.Errorf("saldo tras abono = %d, esperaba 28000", tras.SaldoCent)
	}

	// Sobrepago -> 409.
	w = e.do(t, http.MethodPost, "/api/v1/ventas/"+venta.Venta.ID.String()+"/pagos", map[string]any{
		"metodo": "abono_fiado", "monto_cent": 999999,
	})
	if w.Code != http.StatusConflict {
		t.Errorf("sobrepago: status = %d, esperaba 409", w.Code)
	}
}

func TestConvertirCotizacion_StockInsuficiente(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	prodID := crearProducto(t, e, "Motor 5HP", 250000, 0)

	w := e.do(t, http.MethodPost, "/api/v1/cotizaciones", map[string]any{
		"cliente_id": clienteIDTest,
		"items":      []map[string]any{{"producto_id": prodID, "cantidad": 1}},
	})
	cot := decode[domain.Cotizacion](t, w)
	e.do(t, http.MethodPost, "/api/v1/cotizaciones/"+cot.ID.String()+"/enviar", nil)
	e.do(t, http.MethodPost, "/api/v1/cotizaciones/"+cot.ID.String()+"/aceptar", nil)

	w = e.do(t, http.MethodPost, "/api/v1/cotizaciones/"+cot.ID.String()+"/convertir", map[string]any{})
	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, esperaba 409 (ErrStockInsuficiente), body = %s", w.Code, w.Body.String())
	}
}

func TestEntregarItem(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	prodID := crearProducto(t, e, "Motor 5HP", 250000, 0)

	w := e.do(t, http.MethodPost, "/api/v1/ventas", map[string]any{
		"cliente_id": clienteIDTest, "permitir_pedido": true,
		"items": []map[string]any{{"producto_id": prodID, "cantidad": 1}},
	})
	venta := decode[ventaResp](t, w)
	itemID := venta.Venta.Items[0].ID

	// Sin stock todavía: 409, no 500.
	w = e.do(t, http.MethodPost, "/api/v1/ventas/"+venta.Venta.ID.String()+"/items/"+itemID.String()+"/entregar", nil)
	if w.Code != http.StatusConflict {
		t.Fatalf("entregar sin stock: status = %d, body = %s", w.Code, w.Body.String())
	}

	e.do(t, http.MethodPut, "/api/v1/productos/"+prodID.String(), map[string]any{
		"nombre": "Motor 5HP", "precio_venta_cent": 250000, "stock": 1,
	})

	w = e.do(t, http.MethodPost, "/api/v1/ventas/"+venta.Venta.ID.String()+"/items/"+itemID.String()+"/entregar", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("entregar con stock: status = %d, body = %s", w.Code, w.Body.String())
	}
	if decode[ventaResp](t, w).TienePendiente {
		t.Error("no debía quedar pendiente tras entregar el único ítem")
	}

	// Repetir la entrega ya no debe ser posible.
	w = e.do(t, http.MethodPost, "/api/v1/ventas/"+venta.Venta.ID.String()+"/items/"+itemID.String()+"/entregar", nil)
	if w.Code != http.StatusConflict {
		t.Errorf("segunda entrega: status = %d, esperaba 409", w.Code)
	}
}

func TestListarPendientes(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	prodID := crearProducto(t, e, "Motor 5HP", 250000, 0)
	w := e.do(t, http.MethodPost, "/api/v1/ventas", map[string]any{
		"cliente_id": clienteIDTest, "permitir_pedido": true,
		"items": []map[string]any{{"producto_id": prodID, "cantidad": 1}},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("crear venta: status = %d", w.Code)
	}

	w = e.do(t, http.MethodGet, "/api/v1/entregas-pendientes", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var lista struct {
		Pendientes []struct {
			ProductoID uuid.UUID `json:"ProductoID"`
		} `json:"pendientes"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &lista); err != nil {
		t.Fatal(err)
	}
	if len(lista.Pendientes) != 1 || lista.Pendientes[0].ProductoID != prodID {
		t.Errorf("pendientes = %+v", lista.Pendientes)
	}
}

func TestObtenerVenta_NoEncontrado(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	w := e.do(t, http.MethodGet, "/api/v1/ventas/"+uuid.New().String(), nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, esperaba 404", w.Code)
	}
}

func TestCrearYListarClientes(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)

	// Sin NIT: debe quedar "CF" (consumidor final) en la respuesta.
	w := e.do(t, http.MethodPost, "/api/v1/clientes", map[string]any{
		"nombre": "Zulema Pérez", "telefono": "50255551234",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("crear cliente sin NIT: status = %d, body = %s", w.Code, w.Body.String())
	}
	creado := decode[domain.Cliente](t, w)
	if creado.NIT != "CF" {
		t.Errorf("NIT = %q, esperaba \"CF\" por defecto", creado.NIT)
	}
	if creado.Telefono != "50255551234" {
		t.Errorf("telefono = %q", creado.Telefono)
	}

	// Con NIT explícito: se respeta.
	w = e.do(t, http.MethodPost, "/api/v1/clientes", map[string]any{
		"nombre": "Abarrotería El Sol", "nit": "1234567-8",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("crear cliente con NIT: status = %d, body = %s", w.Code, w.Body.String())
	}
	if got := decode[domain.Cliente](t, w).NIT; got != "1234567-8" {
		t.Errorf("NIT = %q, esperaba \"1234567-8\"", got)
	}

	// Sin nombre: binding inválido → 400.
	w = e.do(t, http.MethodPost, "/api/v1/clientes", map[string]any{"telefono": "555"})
	if w.Code != http.StatusBadRequest {
		t.Errorf("crear sin nombre: status = %d, esperaba 400", w.Code)
	}

	// Listado ordenado por nombre.
	w = e.do(t, http.MethodGet, "/api/v1/clientes", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listar clientes: status = %d", w.Code)
	}
	var lista struct {
		Clientes []domain.Cliente `json:"clientes"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &lista); err != nil {
		t.Fatal(err)
	}
	if len(lista.Clientes) != 2 {
		t.Fatalf("clientes listados = %d, esperaba 2", len(lista.Clientes))
	}
	if lista.Clientes[0].Nombre != "Abarrotería El Sol" {
		t.Errorf("primer cliente = %q, esperaba orden por nombre", lista.Clientes[0].Nombre)
	}
}

func TestListarCotizaciones(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)

	w := e.do(t, http.MethodGet, "/api/v1/cotizaciones", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listar vacío: status = %d", w.Code)
	}

	prodID := crearProducto(t, e, "Arena m3", 15000, 20)
	w = e.do(t, http.MethodPost, "/api/v1/cotizaciones", map[string]any{
		"cliente_id": clienteIDTest,
		"items":      []map[string]any{{"producto_id": prodID, "cantidad": 2}},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("crear cotización: status = %d, body = %s", w.Code, w.Body.String())
	}

	w = e.do(t, http.MethodGet, "/api/v1/cotizaciones", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listar: status = %d", w.Code)
	}
	var lista struct {
		Cotizaciones []domain.Cotizacion `json:"cotizaciones"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &lista); err != nil {
		t.Fatal(err)
	}
	if len(lista.Cotizaciones) != 1 {
		t.Fatalf("cotizaciones listadas = %d, esperaba 1", len(lista.Cotizaciones))
	}
	if len(lista.Cotizaciones[0].Items) != 1 || lista.Cotizaciones[0].Estado != domain.CotizacionDraft {
		t.Errorf("cotización = %+v", lista.Cotizaciones[0])
	}
}

func TestListarVentas(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)

	w := e.do(t, http.MethodGet, "/api/v1/ventas", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listar vacío: status = %d", w.Code)
	}

	prodID := crearProducto(t, e, "Lámina", 12000, 10)
	w = e.do(t, http.MethodPost, "/api/v1/ventas", map[string]any{
		"cliente_id": clienteIDTest, "es_credito": true,
		"items": []map[string]any{{"producto_id": prodID, "cantidad": 4}}, // total 48000
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("crear venta: status = %d, body = %s", w.Code, w.Body.String())
	}

	w = e.do(t, http.MethodGet, "/api/v1/ventas", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listar: status = %d", w.Code)
	}
	var lista struct {
		Ventas []struct {
			ID                 uuid.UUID `json:"ID"`
			EsCredito          bool      `json:"EsCredito"`
			TotalCent          int64     `json:"TotalCent"`
			SaldoPendienteCent int64     `json:"SaldoPendienteCent"`
			TienePendientes    bool      `json:"TienePendientes"`
		} `json:"ventas"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &lista); err != nil {
		t.Fatal(err)
	}
	if len(lista.Ventas) != 1 {
		t.Fatalf("ventas listadas = %d, esperaba 1", len(lista.Ventas))
	}
	v := lista.Ventas[0]
	if v.TotalCent != 48000 || v.SaldoPendienteCent != 48000 {
		t.Errorf("total = %d, saldo = %d, esperaba 48000/48000", v.TotalCent, v.SaldoPendienteCent)
	}
	if !v.EsCredito || v.TienePendientes {
		t.Errorf("EsCredito = %v, TienePendientes = %v", v.EsCredito, v.TienePendientes)
	}
}
