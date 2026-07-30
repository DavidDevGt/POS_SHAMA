import { HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule } from '@angular/forms';

import { ApiClient } from '../../core/services/api.client';
import {
  Cliente,
  MetodoPago,
  Producto,
  VentaDetalle,
  formatearQuetzales,
} from '../../core/models/domain.models';

interface LineaCarrito {
  producto: Producto;
  cantidad: number;
}

@Component({
  selector: 'app-ventas-page',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule],
  template: `
    <h1>Ventas</h1>

    <div class="pos">
      <section class="catalogo">
        <h2>Catálogo</h2>
        @if (productos().length === 0) {
          <p>No hay productos. Cárgalos en Inventario.</p>
        } @else {
          @for (p of productos(); track p.ID) {
            <button type="button" class="prod" (click)="agregar(p)">
              <span>{{ p.Nombre }}</span>
              <span class="prod-precio">{{ q(p.PrecioVenta) }}</span>
              <span class="prod-stock" [class.sin]="p.Stock === 0">stock: {{ p.Stock }}</span>
            </button>
          }
        }
      </section>

      <section class="carrito">
        <h2>Carrito</h2>
        @if (carrito().length === 0) {
          <p>Agrega productos del catálogo.</p>
        } @else {
          <table>
            <tbody>
              @for (l of carrito(); track l.producto.ID) {
                <tr>
                  <td>{{ l.producto.Nombre }}</td>
                  <td>
                    <button type="button" (click)="restar(l.producto.ID)">−</button>
                    {{ l.cantidad }}
                    <button type="button" (click)="agregar(l.producto)">+</button>
                  </td>
                  <td class="der">{{ q(l.producto.PrecioVenta * l.cantidad) }}</td>
                  <td><button type="button" (click)="quitar(l.producto.ID)">✕</button></td>
                </tr>
              }
            </tbody>
          </table>
          <p class="total">Total: <strong>{{ q(total()) }}</strong></p>

          <form [formGroup]="form" class="opciones">
            <label>
              Cliente
              <select formControlName="clienteId">
                <option value="">Consumidor final</option>
                @for (c of clientes(); track c.ID) {
                  <option [value]="c.ID">{{ c.Nombre }}</option>
                }
              </select>
            </label>
            <label>
              Método de pago
              <select formControlName="metodo">
                <option value="efectivo">Efectivo</option>
                <option value="tarjeta">Tarjeta</option>
                <option value="abono_fiado">Fiado (crédito)</option>
              </select>
            </label>
            <label class="check">
              <input type="checkbox" formControlName="permitirPedido" />
              Vender bajo pedido (autoriza ítems sin stock)
            </label>
          </form>

          <button type="button" class="confirmar" [disabled]="guardando()" (click)="confirmar()">
            Confirmar venta
          </button>
        }

        @if (error()) {
          <p class="error">{{ error() }}</p>
          @if (ofrecerPedido()) {
            <button type="button" class="bajo-pedido" (click)="venderBajoPedido()">
              Vender bajo pedido y reintentar
            </button>
          }
        }
      </section>
    </div>

    @if (resultado(); as r) {
      <section class="resultado">
        <h2>Venta registrada</h2>
        <p>Total: {{ q(r.total_cent) }}</p>
        <p>Pagado: {{ q(r.pagado_cent) }}</p>
        <p [class.deuda]="r.saldo_pendiente_cent > 0">Saldo pendiente: {{ q(r.saldo_pendiente_cent) }}</p>
        <p>Certificación FEL: {{ certificacion(r) }}</p>
        @if (r.tiene_pendientes) {
          <p class="aviso">Tiene ítems bajo pedido pendientes de entrega.</p>
        }
      </section>
    }
  `,
  styles: `
    .pos { display: flex; gap: 1.5rem; flex-wrap: wrap; align-items: flex-start; }
    .catalogo, .carrito { flex: 1 1 20rem; }
    .prod {
      display: flex; justify-content: space-between; gap: 0.5rem; width: 100%;
      padding: 0.5rem 0.75rem; margin-bottom: 0.4rem; background: #fff; border: 1px solid #e4e4e4;
      border-radius: 4px; cursor: pointer; text-align: left;
    }
    .prod-precio { color: #333; }
    .prod-stock { color: #666; font-size: 0.85rem; }
    .prod-stock.sin { color: #b00020; }
    table { width: 100%; border-collapse: collapse; background: #fff; }
    td { padding: 0.4rem 0.5rem; border-bottom: 1px solid #e4e4e4; }
    td.der { text-align: right; }
    .total { text-align: right; margin: 0.5rem 0; }
    .opciones { display: flex; flex-direction: column; gap: 0.5rem; margin: 0.75rem 0; }
    .opciones label { display: flex; flex-direction: column; gap: 0.2rem; font-size: 0.9rem; }
    .opciones .check { flex-direction: row; align-items: center; gap: 0.4rem; }
    .confirmar { padding: 0.5rem 1rem; }
    .bajo-pedido { margin-top: 0.5rem; }
    .error { color: #b00020; }
    .resultado { margin-top: 1.5rem; background: #fff; padding: 1rem; border-left: 3px solid var(--color-primario); }
    .deuda { color: #b00020; }
    .aviso { color: #8a6d00; }
  `,
})
export class VentasPageComponent {
  private readonly api = inject(ApiClient);
  private readonly fb = inject(FormBuilder);

  readonly productos = signal<Producto[]>([]);
  readonly clientes = signal<Cliente[]>([]);
  readonly carrito = signal<LineaCarrito[]>([]);
  readonly resultado = signal<VentaDetalle | null>(null);
  readonly guardando = signal(false);
  readonly error = signal<string | null>(null);
  readonly ofrecerPedido = signal(false);

  // Total solo para vista previa: aritmética en centavos enteros. El monto
  // autoritativo lo devuelve el backend en `total_cent`.
  readonly total = computed(() =>
    this.carrito().reduce((suma, l) => suma + l.producto.PrecioVenta * l.cantidad, 0),
  );

  readonly form = this.fb.nonNullable.group({
    clienteId: [''],
    metodo: ['efectivo' as MetodoPago],
    permitirPedido: [false],
  });

  constructor() {
    this.api.listarProductos().subscribe({
      next: (r) => this.productos.set(r.productos ?? []),
      error: () => this.error.set('No se pudo cargar el catálogo. ¿Está corriendo el backend?'),
    });
    this.api.listarClientes().subscribe({
      next: (r) => this.clientes.set(r.clientes ?? []),
      error: () => {},
    });
  }

  q(c: number): string {
    return formatearQuetzales(c);
  }

  certificacion(r: VentaDetalle): string {
    return r.venta.EstadoCertificacion;
  }

  agregar(p: Producto): void {
    this.carrito.update((lineas) => {
      const existente = lineas.find((l) => l.producto.ID === p.ID);
      if (existente) {
        return lineas.map((l) => (l.producto.ID === p.ID ? { ...l, cantidad: l.cantidad + 1 } : l));
      }
      return [...lineas, { producto: p, cantidad: 1 }];
    });
  }

  restar(productoId: string): void {
    this.carrito.update((lineas) =>
      lineas
        .map((l) => (l.producto.ID === productoId ? { ...l, cantidad: l.cantidad - 1 } : l))
        .filter((l) => l.cantidad > 0),
    );
  }

  quitar(productoId: string): void {
    this.carrito.update((lineas) => lineas.filter((l) => l.producto.ID !== productoId));
  }

  confirmar(): void {
    const items = this.carrito().map((l) => ({ producto_id: l.producto.ID, cantidad: l.cantidad }));
    if (items.length === 0) return;

    const { clienteId, metodo, permitirPedido } = this.form.getRawValue();
    const esCredito = metodo === 'abono_fiado';
    if (esCredito && !clienteId) {
      this.error.set('El fiado requiere seleccionar un cliente.');
      return;
    }

    this.guardando.set(true);
    this.error.set(null);
    this.ofrecerPedido.set(false);
    this.resultado.set(null);

    this.api
      .crearVenta({
        cliente_id: clienteId || undefined,
        es_credito: esCredito,
        permitir_pedido: permitirPedido || undefined,
        items,
      })
      .subscribe({
        next: (venta) => this.trasVenta(venta, metodo, esCredito),
        error: (e: HttpErrorResponse) => {
          this.guardando.set(false);
          if (e.status === 409) {
            // Stock insuficiente (ErrStockInsuficiente): se ofrece bajo pedido.
            this.ofrecerPedido.set(true);
            this.error.set(this.mensajeBackend(e) ?? 'Stock insuficiente. Puedes venderlo bajo pedido.');
          } else {
            this.error.set(this.mensajeBackend(e) ?? 'No se pudo registrar la venta.');
          }
        },
      });
  }

  venderBajoPedido(): void {
    this.form.patchValue({ permitirPedido: true });
    this.confirmar();
  }

  private trasVenta(venta: VentaDetalle, metodo: MetodoPago, esCredito: boolean): void {
    // Venta de contado: se liquida en el acto con el método elegido. El fiado
    // queda con saldo pendiente (se abona luego vía registrarPago).
    if (!esCredito) {
      this.api.registrarPago(venta.venta.ID, { metodo, monto_cent: venta.total_cent }).subscribe({
        next: (actualizada) => this.finalizar(actualizada),
        error: () => this.finalizar(venta),
      });
      return;
    }
    this.finalizar(venta);
  }

  private finalizar(venta: VentaDetalle): void {
    this.resultado.set(venta);
    this.carrito.set([]);
    this.guardando.set(false);
    this.ofrecerPedido.set(false);
    this.form.patchValue({ permitirPedido: false });
  }

  private mensajeBackend(e: HttpErrorResponse): string | null {
    const err = e.error;
    return err && typeof err === 'object' && typeof err.error === 'string' ? err.error : null;
  }
}
