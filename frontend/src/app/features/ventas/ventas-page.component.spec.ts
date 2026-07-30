import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { environment } from '../../../environments/environment';
import { VentasPageComponent } from './ventas-page.component';

describe('VentasPageComponent', () => {
  let fixture: ComponentFixture<VentasPageComponent>;
  let httpMock: HttpTestingController;
  const base = environment.apiUrl;

  const CEMENTO = { ID: 'p1', Nombre: 'Cemento', PrecioVenta: 8500, Stock: 10, Activo: true };

  const ventaResp = {
    venta: { ID: 'v1', EstadoCertificacion: 'pendiente_certificacion', Items: [], Pagos: [] },
    total_cent: 17000,
    pagado_cent: 0,
    saldo_pendiente_cent: 17000,
    saldada: false,
    tiene_pendientes: false,
  };

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [VentasPageComponent],
      providers: [provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    httpMock = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(VentasPageComponent);
  });

  afterEach(() => httpMock.verify());

  function cargarInicial(productos: unknown[] = [CEMENTO], clientes: unknown[] = []) {
    fixture.detectChanges();
    httpMock.expectOne(`${base}/productos`).flush({ productos });
    httpMock.expectOne(`${base}/clientes`).flush({ clientes });
  }

  it('muestra el catálogo cargado', () => {
    cargarInicial();
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Cemento');
  });

  it('acumula cantidades en el carrito y calcula el total en centavos', () => {
    cargarInicial();
    const comp = fixture.componentInstance;
    comp.agregar(CEMENTO as never);
    comp.agregar(CEMENTO as never);
    expect(comp.total()).toBe(17000);
  });

  it('venta de contado registra el pago completo con el método elegido', () => {
    cargarInicial();
    const comp = fixture.componentInstance;
    comp.agregar(CEMENTO as never);
    comp.agregar(CEMENTO as never);
    comp.confirmar();

    const ventaReq = httpMock.expectOne(`${base}/ventas`);
    expect(ventaReq.request.body.es_credito).toBe(false);
    expect(ventaReq.request.body.items).toEqual([{ producto_id: 'p1', cantidad: 2 }]);
    ventaReq.flush(ventaResp);

    const pagoReq = httpMock.expectOne(`${base}/ventas/v1/pagos`);
    expect(pagoReq.request.body).toEqual({ metodo: 'efectivo', monto_cent: 17000 });
    pagoReq.flush({ ...ventaResp, pagado_cent: 17000, saldo_pendiente_cent: 0, saldada: true });

    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Venta registrada');
    expect(comp.carrito().length).toBe(0);
  });

  it('el fiado exige seleccionar cliente (no dispara HTTP)', () => {
    cargarInicial();
    const comp = fixture.componentInstance;
    comp.agregar(CEMENTO as never);
    comp.form.patchValue({ metodo: 'abono_fiado' });
    comp.confirmar();

    httpMock.expectNone(`${base}/ventas`);
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('El fiado requiere');
  });

  it('el fiado con cliente crea la venta a crédito sin registrar pago', () => {
    cargarInicial([CEMENTO], [{ ID: 'c1', Nombre: 'Don Beto', Telefono: '', NIT: 'CF' }]);
    const comp = fixture.componentInstance;
    comp.agregar(CEMENTO as never);
    comp.form.patchValue({ metodo: 'abono_fiado', clienteId: 'c1' });
    comp.confirmar();

    const ventaReq = httpMock.expectOne(`${base}/ventas`);
    expect(ventaReq.request.body.es_credito).toBe(true);
    expect(ventaReq.request.body.cliente_id).toBe('c1');
    ventaReq.flush({ ...ventaResp, total_cent: 8500, saldo_pendiente_cent: 8500 });

    httpMock.expectNone(`${base}/ventas/v1/pagos`); // el fiado no se liquida al vender
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Venta registrada');
  });

  it('ante un 409 de stock ofrece vender bajo pedido y reintenta con permitir_pedido', () => {
    cargarInicial();
    const comp = fixture.componentInstance;
    comp.agregar(CEMENTO as never);
    comp.confirmar();

    httpMock
      .expectOne(`${base}/ventas`)
      .flush({ error: 'stock insuficiente' }, { status: 409, statusText: 'Conflict' });

    fixture.detectChanges();
    expect(comp.ofrecerPedido()).toBe(true);
    expect(fixture.nativeElement.textContent).toContain('stock insuficiente');

    comp.venderBajoPedido();
    const retry = httpMock.expectOne(`${base}/ventas`);
    expect(retry.request.body.permitir_pedido).toBe(true);
    retry.flush({ ...ventaResp, tiene_pendientes: true });

    httpMock
      .expectOne(`${base}/ventas/v1/pagos`)
      .flush({ ...ventaResp, tiene_pendientes: true, pagado_cent: 17000, saldo_pendiente_cent: 0 });

    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('pendientes de entrega');
  });
});
