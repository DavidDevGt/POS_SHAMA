import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';
import {
  Cliente,
  Cotizacion,
  Producto,
  VentaDetalle,
  VentaResumen,
  ItemPendiente,
  MetodoPago,
  Centavos,
} from '../models/domain.models';

/**
 * Cliente HTTP hacia el backend.
 *
 * NOTA ARQUITECTÓNICA (ADR-0003): en el diseño final, la UI del punto de
 * venta lee y escribe contra SQLite local vía PowerSync, y este cliente
 * queda solo para operaciones que exigen backend (configuración,
 * administración). Hasta que la PoC de sync se complete (riesgo #2 del
 * documento maestro), la app habla HTTP directo — por eso este servicio
 * concentra TODAS las llamadas: cuando llegue PowerSync, el reemplazo
 * ocurre aquí, no en cada componente.
 */
@Injectable({ providedIn: 'root' })
export class ApiClient {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  listarProductos(): Observable<{ productos: Producto[] | null }> {
    return this.http.get<{ productos: Producto[] | null }>(`${this.base}/productos`);
  }

  crearProducto(p: {
    nombre: string;
    precio_venta_cent: Centavos;
    costo_cent?: Centavos;
    stock?: number;
    categoria?: string;
  }): Observable<Producto> {
    return this.http.post<Producto>(`${this.base}/productos`, p);
  }

  // --- Clientes ---

  listarClientes(): Observable<{ clientes: Cliente[] | null }> {
    return this.http.get<{ clientes: Cliente[] | null }>(`${this.base}/clientes`);
  }

  crearCliente(c: { nombre: string; telefono?: string; nit?: string }): Observable<Cliente> {
    return this.http.post<Cliente>(`${this.base}/clientes`, c);
  }

  // --- Cotizaciones ---

  listarCotizaciones(): Observable<{ cotizaciones: Cotizacion[] | null }> {
    return this.http.get<{ cotizaciones: Cotizacion[] | null }>(`${this.base}/cotizaciones`);
  }

  crearCotizacion(c: {
    cliente_id: string;
    dias_vigencia?: number;
    items: { producto_id: string; cantidad: number }[];
  }): Observable<Cotizacion> {
    return this.http.post<Cotizacion>(`${this.base}/cotizaciones`, c);
  }

  enviarCotizacion(id: string): Observable<Cotizacion> {
    return this.http.post<Cotizacion>(`${this.base}/cotizaciones/${id}/enviar`, {});
  }

  aceptarCotizacion(id: string): Observable<Cotizacion> {
    return this.http.post<Cotizacion>(`${this.base}/cotizaciones/${id}/aceptar`, {});
  }

  convertirCotizacion(id: string, esCredito: boolean, permitirPedido?: boolean): Observable<VentaDetalle> {
    // `permitir_pedido` solo viaja cuando se decide explícitamente, para no
    // alterar el default del backend ni el contrato mínimo de conversión.
    const body: { es_credito: boolean; permitir_pedido?: boolean } = { es_credito: esCredito };
    if (permitirPedido !== undefined) body.permitir_pedido = permitirPedido;
    return this.http.post<VentaDetalle>(`${this.base}/cotizaciones/${id}/convertir`, body);
  }

  // --- Ventas ---

  listarVentas(): Observable<{ ventas: VentaResumen[] | null }> {
    return this.http.get<{ ventas: VentaResumen[] | null }>(`${this.base}/ventas`);
  }

  crearVenta(v: {
    cliente_id?: string;
    es_credito?: boolean;
    permitir_pedido?: boolean;
    items: { producto_id: string; cantidad: number }[];
  }): Observable<VentaDetalle> {
    return this.http.post<VentaDetalle>(`${this.base}/ventas`, v);
  }

  obtenerVenta(id: string): Observable<VentaDetalle> {
    return this.http.get<VentaDetalle>(`${this.base}/ventas/${id}`);
  }

  registrarPago(
    ventaId: string,
    pago: { metodo: MetodoPago; monto_cent: Centavos; referencia_pasarela?: string },
  ): Observable<VentaDetalle> {
    return this.http.post<VentaDetalle>(`${this.base}/ventas/${ventaId}/pagos`, pago);
  }

  entregarItem(ventaId: string, itemId: string): Observable<VentaDetalle> {
    return this.http.post<VentaDetalle>(`${this.base}/ventas/${ventaId}/items/${itemId}/entregar`, {});
  }

  // --- Entregas pendientes ---

  listarPendientes(): Observable<{ pendientes: ItemPendiente[] | null }> {
    return this.http.get<{ pendientes: ItemPendiente[] | null }>(`${this.base}/entregas-pendientes`);
  }
}
