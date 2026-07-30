import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { environment } from '../../../environments/environment';
import { ApiClient } from './api.client';

describe('ApiClient', () => {
  let client: ApiClient;
  let httpMock: HttpTestingController;
  const base = environment.apiUrl;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [ApiClient, provideHttpClient(), provideHttpClientTesting()],
    });
    client = TestBed.inject(ApiClient);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  it('listarProductos hace GET a /productos', () => {
    client.listarProductos().subscribe();
    const req = httpMock.expectOne(`${base}/productos`);
    expect(req.request.method).toBe('GET');
    req.flush({ productos: [] });
  });

  it('crearProducto envía los centavos tal como se le pasan, sin reinterpretarlos', () => {
    client.crearProducto({ nombre: 'Cemento', precio_venta_cent: 8500, stock: 10 }).subscribe();
    const req = httpMock.expectOne(`${base}/productos`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ nombre: 'Cemento', precio_venta_cent: 8500, stock: 10 });
    req.flush({});
  });

  it('convertirCotizacion manda es_credito en el body', () => {
    client.convertirCotizacion('cot-1', true).subscribe();
    const req = httpMock.expectOne(`${base}/cotizaciones/cot-1/convertir`);
    expect(req.request.body).toEqual({ es_credito: true });
    req.flush({});
  });

  it('convertirCotizacion agrega permitir_pedido solo cuando se especifica', () => {
    client.convertirCotizacion('cot-2', false, true).subscribe();
    const req = httpMock.expectOne(`${base}/cotizaciones/cot-2/convertir`);
    expect(req.request.body).toEqual({ es_credito: false, permitir_pedido: true });
    req.flush({});
  });

  it('registrarPago apunta a /ventas/:id/pagos', () => {
    client.registrarPago('venta-1', { metodo: 'abono_fiado', monto_cent: 20000 }).subscribe();
    const req = httpMock.expectOne(`${base}/ventas/venta-1/pagos`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ metodo: 'abono_fiado', monto_cent: 20000 });
    req.flush({});
  });

  it('listarClientes hace GET a /clientes', () => {
    client.listarClientes().subscribe();
    const req = httpMock.expectOne(`${base}/clientes`);
    expect(req.request.method).toBe('GET');
    req.flush({ clientes: [] });
  });

  it('crearCliente hace POST a /clientes con el body tal cual', () => {
    client.crearCliente({ nombre: 'Ferretería El Sol', telefono: '55551234' }).subscribe();
    const req = httpMock.expectOne(`${base}/clientes`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ nombre: 'Ferretería El Sol', telefono: '55551234' });
    req.flush({});
  });

  it('listarCotizaciones hace GET a /cotizaciones', () => {
    client.listarCotizaciones().subscribe();
    const req = httpMock.expectOne(`${base}/cotizaciones`);
    expect(req.request.method).toBe('GET');
    req.flush({ cotizaciones: [] });
  });

  it('listarVentas hace GET a /ventas', () => {
    client.listarVentas().subscribe();
    const req = httpMock.expectOne(`${base}/ventas`);
    expect(req.request.method).toBe('GET');
    req.flush({ ventas: [] });
  });

  it('crearVenta hace POST a /ventas propagando permitir_pedido', () => {
    client
      .crearVenta({ es_credito: false, permitir_pedido: true, items: [{ producto_id: 'p1', cantidad: 2 }] })
      .subscribe();
    const req = httpMock.expectOne(`${base}/ventas`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({
      es_credito: false,
      permitir_pedido: true,
      items: [{ producto_id: 'p1', cantidad: 2 }],
    });
    req.flush({});
  });

  it('entregarItem apunta a /ventas/:id/items/:itemId/entregar', () => {
    client.entregarItem('venta-9', 'item-3').subscribe();
    const req = httpMock.expectOne(`${base}/ventas/venta-9/items/item-3/entregar`);
    expect(req.request.method).toBe('POST');
    req.flush({});
  });

  it('listarPendientes hace GET a /entregas-pendientes', () => {
    client.listarPendientes().subscribe();
    const req = httpMock.expectOne(`${base}/entregas-pendientes`);
    expect(req.request.method).toBe('GET');
    req.flush({ pendientes: [] });
  });
});
