package app

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"pos-shama/internal/domain"
	"pos-shama/internal/storage/storagetest"
)

// entorno agrupa las dependencias fake de un test y valores fijos de
// negocio/usuario/cliente, para no repetir el boilerplate en cada caso.
type entorno struct {
	svc       *Service
	productos *storagetest.ProductoRepo
	clientes  *storagetest.ClienteRepo
	ventas    *storagetest.VentaRepo
	negocioID uuid.UUID
	clienteID uuid.UUID
	usuarioID uuid.UUID
}

func nuevoEntorno(regimen domain.RegimenFiscal, productosIniciales ...domain.Producto) *entorno {
	negocioID := uuid.New()
	e := &entorno{
		productos: storagetest.NewProductoRepo(productosIniciales...),
		clientes:  storagetest.NewClienteRepo(),
		ventas:    storagetest.NewVentaRepo(),
		negocioID: negocioID,
		clienteID: uuid.New(),
		usuarioID: uuid.New(),
	}
	e.ventas.Productos = e.productos // refleja descuento de stock real, como Postgres
	negocios := storagetest.NewNegocioRepo(domain.ConfiguracionFiscal{
		NegocioID: negocioID, NIT: "1234567-8", Regimen: regimen,
	})
	e.svc = NewService(e.productos, e.clientes, storagetest.NewCotizacionRepo(), e.ventas, negocios)
	return e
}

func producto(negocioID uuid.UUID, nombre string, precio domain.Centavos, stock int64) domain.Producto {
	return domain.Producto{ID: uuid.New(), NegocioID: negocioID, Nombre: nombre, PrecioVenta: precio, Stock: stock, Activo: true}
}

func TestCrearVentaDirecta(t *testing.T) {
	t.Run("sin ítems falla", func(t *testing.T) {
		e := nuevoEntorno(domain.RegimenGeneral)
		_, err := e.svc.CrearVentaDirecta(context.Background(), VentaNueva{NegocioID: e.negocioID, CreadaPor: e.usuarioID})
		if !errors.Is(err, domain.ErrSinItems) {
			t.Errorf("esperaba ErrSinItems, obtuve %v", err)
		}
	})

	t.Run("con stock suficiente descuenta y marca entregado", func(t *testing.T) {
		e := nuevoEntorno(domain.RegimenGeneral)
		p := producto(e.negocioID, "Clavo", 1500, 10)
		e.productos.Crear(context.Background(), &p)

		v, err := e.svc.CrearVentaDirecta(context.Background(), VentaNueva{
			NegocioID: e.negocioID, CreadaPor: e.usuarioID,
			Items: []ItemNuevo{{ProductoID: p.ID, Cantidad: 3}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if v.Items[0].EstadoEntrega != domain.EntregaInmediata {
			t.Errorf("estado = %s, esperaba %s", v.Items[0].EstadoEntrega, domain.EntregaInmediata)
		}
		if e.productos.Stock(p.ID) != 7 {
			t.Errorf("stock tras vender 3 de 10 = %d, esperaba 7", e.productos.Stock(p.ID))
		}
		if v.RegimenAlVender != domain.RegimenGeneral {
			t.Errorf("RegimenAlVender = %s, esperaba congelar el régimen actual", v.RegimenAlVender)
		}
	})

	t.Run("sin stock y sin permitir_pedido rechaza toda la venta", func(t *testing.T) {
		e := nuevoEntorno(domain.RegimenGeneral)
		p := producto(e.negocioID, "Motor 5HP", 250000, 0)
		e.productos.Crear(context.Background(), &p)

		_, err := e.svc.CrearVentaDirecta(context.Background(), VentaNueva{
			NegocioID: e.negocioID, CreadaPor: e.usuarioID,
			Items: []ItemNuevo{{ProductoID: p.ID, Cantidad: 1}},
		})
		if !errors.Is(err, domain.ErrStockInsuficiente) {
			t.Errorf("esperaba ErrStockInsuficiente, obtuve %v", err)
		}
	})

	t.Run("carrito mixto con permitir_pedido: un ítem sale, otro queda pendiente", func(t *testing.T) {
		e := nuevoEntorno(domain.RegimenGeneral)
		conStock := producto(e.negocioID, "Clavo", 1500, 5)
		sinStock := producto(e.negocioID, "Motor 5HP", 250000, 0)
		e.productos.Crear(context.Background(), &conStock)
		e.productos.Crear(context.Background(), &sinStock)

		v, err := e.svc.CrearVentaDirecta(context.Background(), VentaNueva{
			NegocioID: e.negocioID, CreadaPor: e.usuarioID, PermitirPedido: true,
			Items: []ItemNuevo{
				{ProductoID: conStock.ID, Cantidad: 2},
				{ProductoID: sinStock.ID, Cantidad: 1},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !v.TienePendientes() {
			t.Error("la venta debía tener al menos un ítem pendiente")
		}
		if e.productos.Stock(conStock.ID) != 3 {
			t.Errorf("stock del ítem inmediato = %d, esperaba 3", e.productos.Stock(conStock.ID))
		}
		if e.productos.Stock(sinStock.ID) != 0 {
			t.Errorf("stock del ítem pendiente no debía tocarse, quedó en %d", e.productos.Stock(sinStock.ID))
		}
	})
}

func TestConvertirCotizacion(t *testing.T) {
	crearCotizacionAceptada := func(t *testing.T, e *entorno, p domain.Producto, cantidad int64) uuid.UUID {
		t.Helper()
		cot, err := e.svc.CrearCotizacion(context.Background(), CotizacionNueva{
			NegocioID: e.negocioID, ClienteID: e.clienteID, CreadaPor: e.usuarioID,
			Items: []ItemNuevo{{ProductoID: p.ID, Cantidad: cantidad}},
		})
		if err != nil {
			t.Fatalf("crear cotización: %v", err)
		}
		if _, err := e.svc.EnviarCotizacion(context.Background(), e.negocioID, cot.ID); err != nil {
			t.Fatalf("enviar: %v", err)
		}
		if _, err := e.svc.AceptarCotizacion(context.Background(), e.negocioID, cot.ID); err != nil {
			t.Fatalf("aceptar: %v", err)
		}
		return cot.ID
	}

	t.Run("stock insuficiente sin permitir_pedido no crea venta ni marca la cotización", func(t *testing.T) {
		e := nuevoEntorno(domain.RegimenGeneral)
		p := producto(e.negocioID, "Motor 5HP", 250000, 0)
		e.productos.Crear(context.Background(), &p)
		cotID := crearCotizacionAceptada(t, e, p, 1)

		_, err := e.svc.ConvertirCotizacion(context.Background(), e.negocioID, cotID, false, false, e.usuarioID)
		if !errors.Is(err, domain.ErrStockInsuficiente) {
			t.Fatalf("esperaba ErrStockInsuficiente, obtuve %v", err)
		}

		cot, _ := e.svc.cotizaciones.PorID(context.Background(), e.negocioID, cotID)
		if cot.Estado != domain.CotizacionAccepted {
			t.Errorf("la cotización no debía cambiar de estado tras el rechazo, quedó en %s", cot.Estado)
		}
	})

	t.Run("stock insuficiente con permitir_pedido convierte con ítem pendiente", func(t *testing.T) {
		e := nuevoEntorno(domain.RegimenGeneral)
		p := producto(e.negocioID, "Motor 5HP", 250000, 0)
		e.productos.Crear(context.Background(), &p)
		cotID := crearCotizacionAceptada(t, e, p, 1)

		v, err := e.svc.ConvertirCotizacion(context.Background(), e.negocioID, cotID, true, true, e.usuarioID)
		if err != nil {
			t.Fatal(err)
		}
		if v.Items[0].EstadoEntrega != domain.EntregaPendiente {
			t.Errorf("estado = %s, esperaba %s", v.Items[0].EstadoEntrega, domain.EntregaPendiente)
		}
		if !v.EsCredito {
			t.Error("EsCredito no se propagó a la venta")
		}

		cot, _ := e.svc.cotizaciones.PorID(context.Background(), e.negocioID, cotID)
		if cot.Estado != domain.CotizacionConvertida {
			t.Errorf("la cotización debía quedar convertida, estado = %s", cot.Estado)
		}
	})

	t.Run("régimen se congela al momento de vender", func(t *testing.T) {
		e := nuevoEntorno(domain.RegimenPequenoContribuyente)
		p := producto(e.negocioID, "Cemento", 8500, 10)
		e.productos.Crear(context.Background(), &p)
		cotID := crearCotizacionAceptada(t, e, p, 1)

		v, err := e.svc.ConvertirCotizacion(context.Background(), e.negocioID, cotID, false, false, e.usuarioID)
		if err != nil {
			t.Fatal(err)
		}
		if v.RegimenAlVender != domain.RegimenPequenoContribuyente {
			t.Errorf("RegimenAlVender = %s, esperaba %s", v.RegimenAlVender, domain.RegimenPequenoContribuyente)
		}
	})
}

func TestRegistrarAbono(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	p := producto(e.negocioID, "Lámina", 12000, 10)
	e.productos.Crear(context.Background(), &p)

	v, err := e.svc.CrearVentaDirecta(context.Background(), VentaNueva{
		NegocioID: e.negocioID, CreadaPor: e.usuarioID, EsCredito: true,
		Items: []ItemNuevo{{ProductoID: p.ID, Cantidad: 4}}, // total 48000
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("abono parcial reduce el saldo derivado", func(t *testing.T) {
		got, err := e.svc.RegistrarAbono(context.Background(), PagoNuevo{
			NegocioID: e.negocioID, VentaID: v.ID, Metodo: domain.PagoAbonoFiado, Monto: 20000, RecibidoPor: e.usuarioID,
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.SaldoPendiente() != 28000 {
			t.Errorf("saldo = %v, esperaba 28000", got.SaldoPendiente())
		}
	})

	t.Run("sobrepago se rechaza", func(t *testing.T) {
		_, err := e.svc.RegistrarAbono(context.Background(), PagoNuevo{
			NegocioID: e.negocioID, VentaID: v.ID, Metodo: domain.PagoAbonoFiado, Monto: 999999, RecibidoPor: e.usuarioID,
		})
		if !errors.Is(err, domain.ErrPagoExcedeSaldo) {
			t.Errorf("esperaba ErrPagoExcedeSaldo, obtuve %v", err)
		}
	})

	t.Run("venta inexistente", func(t *testing.T) {
		_, err := e.svc.RegistrarAbono(context.Background(), PagoNuevo{
			NegocioID: e.negocioID, VentaID: uuid.New(), Metodo: domain.PagoEfectivo, Monto: 100, RecibidoPor: e.usuarioID,
		})
		if !errors.Is(err, domain.ErrNoEncontrado) {
			t.Errorf("esperaba ErrNoEncontrado, obtuve %v", err)
		}
	})
}

// TestCrearProducto_ValidaAntesDePersistir prueba la red de seguridad del
// dominio llamando al Service directamente, sin pasar por HTTP/Gin — así
// se comprueba que la validación protege a cualquier llamador, no solo al
// que pasa por los tags de binding de httpapi.
func TestCrearProducto_ValidaAntesDePersistir(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)

	t.Run("stock negativo se rechaza", func(t *testing.T) {
		_, err := e.svc.CrearProducto(context.Background(), ProductoNuevo{
			NegocioID: e.negocioID, Nombre: "Clavo", PrecioVenta: 100, Stock: -1,
		})
		if !errors.Is(err, domain.ErrStockNegativo) {
			t.Errorf("esperaba ErrStockNegativo, obtuve %v", err)
		}
	})

	t.Run("nombre vacío se rechaza", func(t *testing.T) {
		_, err := e.svc.CrearProducto(context.Background(), ProductoNuevo{
			NegocioID: e.negocioID, Nombre: "   ", PrecioVenta: 100,
		})
		if !errors.Is(err, domain.ErrNombreRequerido) {
			t.Errorf("esperaba ErrNombreRequerido, obtuve %v", err)
		}
	})

	t.Run("válido se persiste", func(t *testing.T) {
		p, err := e.svc.CrearProducto(context.Background(), ProductoNuevo{
			NegocioID: e.negocioID, Nombre: "Clavo", PrecioVenta: 100, Stock: 5,
		})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := e.productos.PorID(context.Background(), e.negocioID, p.ID); err != nil || got.Stock != 5 {
			t.Errorf("producto no persistido correctamente: %+v, err=%v", got, err)
		}
	})
}

func TestActualizarProducto_RechazaValoresNegativos(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	p := producto(e.negocioID, "Cemento", 8500, 10)
	e.productos.Crear(context.Background(), &p)

	_, err := e.svc.ActualizarProducto(context.Background(), e.negocioID, p.ID, ProductoActualizacion{
		Nombre: "Cemento", PrecioVenta: 8500, Stock: -5,
	})
	if !errors.Is(err, domain.ErrStockNegativo) {
		t.Errorf("esperaba ErrStockNegativo, obtuve %v", err)
	}
	// La actualización rechazada no debe haber tocado el stock persistido.
	if got, _ := e.productos.PorID(context.Background(), e.negocioID, p.ID); got.Stock != 10 {
		t.Errorf("stock persistido = %d, esperaba que quedara intacto en 10", got.Stock)
	}
}

func TestCrearCliente_RequiereNombre(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	_, err := e.svc.CrearCliente(context.Background(), ClienteNuevo{NegocioID: e.negocioID, Nombre: "  "})
	if !errors.Is(err, domain.ErrNombreRequerido) {
		t.Errorf("esperaba ErrNombreRequerido, obtuve %v", err)
	}
}

// TestCotizacionVencida_QuedaExpiradaYPersistida comprueba que la transición
// por tiempo Draft/Sent --> Expired (data-model.md) no solo se refleja en
// memoria (eso ya lo prueba domain/cotizacion_test.go) sino que
// transicionCotizacion la persiste de verdad: se relee con PorID, no se
// reusa el puntero mutado.
func TestCotizacionVencida_QuedaExpiradaYPersistida(t *testing.T) {
	crearYExpirar := func(t *testing.T, estadoInicial domain.EstadoCotizacion, transicion func(ctx context.Context, e *entorno, id uuid.UUID) error) {
		t.Helper()
		e := nuevoEntorno(domain.RegimenGeneral)
		p := producto(e.negocioID, "Cemento", 8500, 10)
		e.productos.Crear(context.Background(), &p)

		cot, err := e.svc.CrearCotizacion(context.Background(), CotizacionNueva{
			NegocioID: e.negocioID, ClienteID: e.clienteID, CreadaPor: e.usuarioID,
			Items: []ItemNuevo{{ProductoID: p.ID, Cantidad: 1}},
		})
		if err != nil {
			t.Fatalf("crear cotización: %v", err)
		}
		if estadoInicial == domain.CotizacionSent {
			if _, err := e.svc.EnviarCotizacion(context.Background(), e.negocioID, cot.ID); err != nil {
				t.Fatalf("enviar: %v", err)
			}
		}
		// Forzar vencimiento mutando directamente el repo fake.
		vencida, _ := e.svc.cotizaciones.PorID(context.Background(), e.negocioID, cot.ID)
		vencida.FechaExpiracion = vencida.FechaExpiracion.AddDate(-1, 0, 0) // un año en el pasado
		if err := e.svc.cotizaciones.Guardar(context.Background(), vencida); err != nil {
			t.Fatalf("forzar vencimiento: %v", err)
		}

		err = transicion(context.Background(), e, cot.ID)
		if !errors.Is(err, domain.ErrCotizacionVencida) {
			t.Fatalf("esperaba ErrCotizacionVencida, obtuve %v", err)
		}

		relectura, err := e.svc.cotizaciones.PorID(context.Background(), e.negocioID, cot.ID)
		if err != nil {
			t.Fatal(err)
		}
		if relectura.Estado != domain.CotizacionExpired {
			t.Errorf("estado persistido = %s, esperaba %s tras releer con PorID", relectura.Estado, domain.CotizacionExpired)
		}
	}

	t.Run("Enviar sobre draft vencida persiste Expired", func(t *testing.T) {
		crearYExpirar(t, domain.CotizacionDraft, func(ctx context.Context, e *entorno, id uuid.UUID) error {
			_, err := e.svc.EnviarCotizacion(ctx, e.negocioID, id)
			return err
		})
	})

	t.Run("Aceptar sobre sent vencida persiste Expired", func(t *testing.T) {
		crearYExpirar(t, domain.CotizacionSent, func(ctx context.Context, e *entorno, id uuid.UUID) error {
			_, err := e.svc.AceptarCotizacion(ctx, e.negocioID, id)
			return err
		})
	})
}

func TestEntregarItemPendiente(t *testing.T) {
	e := nuevoEntorno(domain.RegimenGeneral)
	p := producto(e.negocioID, "Motor 5HP", 250000, 0)
	e.productos.Crear(context.Background(), &p)

	v, err := e.svc.CrearVentaDirecta(context.Background(), VentaNueva{
		NegocioID: e.negocioID, CreadaPor: e.usuarioID, PermitirPedido: true,
		Items: []ItemNuevo{{ProductoID: p.ID, Cantidad: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	itemID := v.Items[0].ID

	t.Run("sin stock todavía falla", func(t *testing.T) {
		_, err := e.svc.EntregarItemPendiente(context.Background(), e.negocioID, v.ID, itemID)
		if !errors.Is(err, domain.ErrStockInsuficiente) {
			t.Errorf("esperaba ErrStockInsuficiente, obtuve %v", err)
		}
	})

	t.Run("con stock ya disponible entrega y descuenta", func(t *testing.T) {
		actualizado := p
		actualizado.Stock = 1
		if err := e.productos.Actualizar(context.Background(), &actualizado); err != nil {
			t.Fatal(err)
		}

		got, err := e.svc.EntregarItemPendiente(context.Background(), e.negocioID, v.ID, itemID)
		if err != nil {
			t.Fatal(err)
		}
		if got.TienePendientes() {
			t.Error("no debía quedar ningún ítem pendiente")
		}
		if e.productos.Stock(p.ID) != 0 {
			t.Errorf("stock final = %d, esperaba 0", e.productos.Stock(p.ID))
		}
	})

	t.Run("entregar dos veces falla la segunda", func(t *testing.T) {
		_, err := e.svc.EntregarItemPendiente(context.Background(), e.negocioID, v.ID, itemID)
		if !errors.Is(err, domain.ErrItemNoPendiente) {
			t.Errorf("esperaba ErrItemNoPendiente, obtuve %v", err)
		}
	})
}
