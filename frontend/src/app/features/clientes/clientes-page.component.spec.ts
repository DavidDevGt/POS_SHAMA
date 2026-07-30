import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { environment } from '../../../environments/environment';
import { ClientesPageComponent } from './clientes-page.component';

describe('ClientesPageComponent', () => {
  let fixture: ComponentFixture<ClientesPageComponent>;
  let httpMock: HttpTestingController;
  const base = environment.apiUrl;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ClientesPageComponent],
      providers: [provideHttpClient(), provideHttpClientTesting()],
    }).compileComponents();

    httpMock = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(ClientesPageComponent);
  });

  afterEach(() => httpMock.verify());

  function cargarInicial(clientes: unknown[] = []) {
    fixture.detectChanges();
    httpMock.expectOne(`${base}/clientes`).flush({ clientes });
  }

  it('carga y muestra los clientes existentes', () => {
    cargarInicial([{ ID: '1', Nombre: 'Ferretería El Sol', Telefono: '55551234', NIT: 'CF' }]);
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Ferretería El Sol');
  });

  it('crea un cliente omitiendo teléfono y NIT vacíos', () => {
    cargarInicial([]);
    const comp = fixture.componentInstance;
    comp.form.setValue({ nombre: 'Juan Pérez', telefono: '', nit: '' });
    comp.crear();

    const req = httpMock.expectOne(`${base}/clientes`);
    expect(req.request.body).toEqual({ nombre: 'Juan Pérez' });
    req.flush({ ID: 'n1', Nombre: 'Juan Pérez', Telefono: '', NIT: 'CF' });

    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Juan Pérez');
  });

  it('deshabilita el botón sin nombre', () => {
    cargarInicial([]);
    fixture.detectChanges();
    const boton = fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement;
    expect(boton.disabled).toBe(true);
  });

  it('muestra error si falla la carga', () => {
    fixture.detectChanges();
    httpMock.expectOne(`${base}/clientes`).error(new ProgressEvent('err'));
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('No se pudo cargar');
  });
});
