import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { environment } from '../../../environments/environment';
import { InventarioPageComponent } from './inventario-page.component';

describe('InventarioPageComponent', () => {
  let fixture: ComponentFixture<InventarioPageComponent>;
  let httpMock: HttpTestingController;
  const base = environment.apiUrl;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [InventarioPageComponent],
      providers: [provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    httpMock = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(InventarioPageComponent);
  });

  afterEach(() => httpMock.verify());

  function cargarInicial(productos: unknown[] = []) {
    fixture.detectChanges(); // dispara el constructor -> cargar()
    httpMock.expectOne(`${base}/productos`).flush({ productos });
  }

  it('carga y muestra el inventario existente', () => {
    cargarInicial([{ ID: '1', Nombre: 'Cemento', PrecioVenta: 8500, Stock: 10, Activo: true }]);
    fixture.detectChanges();

    const texto = fixture.nativeElement.textContent as string;
    expect(texto).toContain('Cemento');
    expect(texto).toContain('Q85.00');
  });

  it('muestra un mensaje de error si falla la carga inicial', () => {
    fixture.detectChanges();
    httpMock.expectOne(`${base}/productos`).error(new ProgressEvent('network error'));
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('No se pudo cargar el inventario');
  });

  it('convierte quetzales a centavos enteros al crear un producto', () => {
    cargarInicial([]);
    const comp = fixture.componentInstance;

    comp.form.setValue({ nombre: 'Clavo 2"', precioQ: 15.5, stock: 20 });
    comp.crear();

    const req = httpMock.expectOne(`${base}/productos`);
    expect(req.request.body).toEqual({ nombre: 'Clavo 2"', precio_venta_cent: 1550, stock: 20 });
    req.flush({ ID: 'nuevo', Nombre: 'Clavo 2"', PrecioVenta: 1550, Stock: 20, Activo: true });

    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Clavo 2"');
  });

  it('marca como agotado un producto con stock 0', () => {
    cargarInicial([{ ID: '1', Nombre: 'Motor 5HP', PrecioVenta: 250000, Stock: 0, Activo: true }]);
    fixture.detectChanges();

    const fila = fixture.nativeElement.querySelector('tr.agotado');
    expect(fila).toBeTruthy();
    expect(fila.textContent).toContain('Motor 5HP');
  });

  it('el botón de agregar queda deshabilitado con el formulario inválido', () => {
    cargarInicial([]);
    fixture.detectChanges();
    const boton = fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement;
    expect(boton.disabled).toBe(true); // nombre vacío y precio null por defecto
  });
});
