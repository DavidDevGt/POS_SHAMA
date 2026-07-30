import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiClient } from '../../core/services/api.client';
import {
  Cliente,
  Cotizacion,
  Producto,
  enlaceWhatsApp,
  formatearQuetzales,
} from '../../core/models/domain.models';

interface LineaCarrito {
  producto: Producto;
  cantidad: number;
}

@Component({
  selector: 'app-cotizaciones-page',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule],
  template: `
    <h1>Cotizaciones</h1>

    <section class="nueva">
      <h2>Nueva cotización</h2>

      <div class="catalogo">
        @for (p of productos(); track p.ID) {
          <button type="button" class="prod" (click)="agregar(p)">
            {{ p.Nombre }} · {{ q(p.PrecioVenta) }}
          </button>
        }
      </div>

      @if (carrito().length > 0) {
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
              </tr>
            }
          </tbody>
        </table>
        <p class="total">Total: <strong>{{ q(total()) }}</strong></p>
      }

      <form [formGroup]="form" (ngSubmit)="crear()" class="opciones">
        <label>
          Cliente
          <select formControlName="clienteId">
            <option value="">— seleccionar —</option>
            @for (c of clientes(); track c.ID) {
              <option [value]="c.ID">{{ c.Nombre }}</option>
            }
          </select>
        </label>
        <label>
          Días de vigencia
          <input type="number" min="1" formControlName="diasVigencia" />
        </label>
        <button type="submit" [disabled]="form.invalid || carrito().length === 0 || guardando()">
          Crear cotización
        </button>
      </form>

      @if (error()) {
        <p class="error">{{ error() }}</p>
      }
      @if (aviso()) {
        <p class="aviso">{{ aviso() }}</p>
      }
    </section>

    <section class="listado">
      <h2>Cotizaciones</h2>
      @if (cotizaciones().length === 0) {
        <p>No hay cotizaciones todavía.</p>
      } @else {
        @for (cot of cotizaciones(); track cot.ID) {
          <div class="cot">
            <div class="cot-cab">
              <strong>{{ nombreCliente(cot.ClienteID) }}</strong>
              <span class="estado">{{ cot.Estado }}</span>
              <span class="cot-total">{{ q(totalCot(cot)) }}</span>
            </div>
            <div class="acciones">
              <a
                class="wa"
                [href]="enlaceWa(cot)"
                target="_blank"
                rel="noopener"
                (click)="marcarEnviada(cot)"
              >Enviar por WhatsApp</a>
              @if (cot.Estado === 'draft' || cot.Estado === 'sent') {
                <button type="button" (click)="aceptar(cot)">Aceptar</button>
              }
              @if (cot.Estado === 'accepted') {
                <button type="button" (click)="convertir(cot)">Convertir a venta</button>
              }
              @if (cot.VentaID) {
                <span class="venta-id">→ venta {{ cot.VentaID }}</span>
              }
            </div>
          </div>
        }
      }
    </section>
  `,
  styles: `
    section { margin-bottom: 1.5rem; }
    .catalogo { display: flex; flex-wrap: wrap; gap: 0.4rem; margin-bottom: 0.75rem; }
    .prod { padding: 0.4rem 0.6rem; background: #fff; border: 1px solid #e4e4e4; border-radius: 4px; cursor: pointer; }
    table { width: 100%; border-collapse: collapse; background: #fff; }
    td { padding: 0.4rem 0.5rem; border-bottom: 1px solid #e4e4e4; }
    td.der { text-align: right; }
    .total { text-align: right; }
    .opciones { display: flex; gap: 0.75rem; align-items: flex-end; flex-wrap: wrap; margin-top: 0.5rem; }
    .opciones label { display: flex; flex-direction: column; gap: 0.2rem; font-size: 0.9rem; }
    .cot { background: #fff; border: 1px solid #e4e4e4; border-radius: 4px; padding: 0.6rem 0.75rem; margin-bottom: 0.5rem; }
    .cot-cab { display: flex; gap: 0.75rem; align-items: center; }
    .estado { color: #666; font-size: 0.85rem; }
    .cot-total { margin-left: auto; }
    .acciones { display: flex; gap: 0.6rem; align-items: center; margin-top: 0.4rem; flex-wrap: wrap; }
    .wa { color: #0a7d34; text-decoration: none; font-weight: 600; }
    .venta-id { color: #666; font-size: 0.85rem; }
    .error { color: #b00020; }
    .aviso { color: #0a7d34; }
  `,
})
export class CotizacionesPageComponent {
  private readonly api = inject(ApiClient);
  private readonly fb = inject(FormBuilder);

  readonly productos = signal<Producto[]>([]);
  readonly clientes = signal<Cliente[]>([]);
  readonly cotizaciones = signal<Cotizacion[]>([]);
  readonly carrito = signal<LineaCarrito[]>([]);
  readonly guardando = signal(false);
  readonly error = signal<string | null>(null);
  readonly aviso = signal<string | null>(null);

  readonly total = computed(() =>
    this.carrito().reduce((suma, l) => suma + l.producto.PrecioVenta * l.cantidad, 0),
  );

  readonly form = this.fb.nonNullable.group({
    clienteId: ['', Validators.required],
    diasVigencia: [15, [Validators.min(1)]],
  });

  constructor() {
    this.api.listarProductos().subscribe({ next: (r) => this.productos.set(r.productos ?? []), error: () => {} });
    this.api.listarClientes().subscribe({ next: (r) => this.clientes.set(r.clientes ?? []), error: () => {} });
    this.api.listarCotizaciones().subscribe({
      next: (r) => this.cotizaciones.set(r.cotizaciones ?? []),
      error: () => this.error.set('No se pudieron cargar las cotizaciones. ¿Está corriendo el backend?'),
    });
  }

  q(c: number): string {
    return formatearQuetzales(c);
  }

  totalCot(cot: Cotizacion): number {
    return cot.Items.reduce((suma, i) => suma + i.PrecioUnitario * i.Cantidad, 0);
  }

  nombreCliente(id: string): string {
    return this.clientes().find((c) => c.ID === id)?.Nombre ?? 'Cliente';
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

  crear(): void {
    const { clienteId, diasVigencia } = this.form.getRawValue();
    const items = this.carrito().map((l) => ({ producto_id: l.producto.ID, cantidad: l.cantidad }));
    if (!clienteId || items.length === 0) return;

    this.guardando.set(true);
    this.error.set(null);
    this.aviso.set(null);
    this.api
      .crearCotizacion({ cliente_id: clienteId, dias_vigencia: diasVigencia, items })
      .subscribe({
        next: (cot) => {
          this.cotizaciones.update((lista) => [cot, ...lista]);
          this.carrito.set([]);
          this.form.reset({ clienteId: '', diasVigencia: 15 });
          this.guardando.set(false);
        },
        error: () => {
          this.error.set('No se pudo crear la cotización.');
          this.guardando.set(false);
        },
      });
  }

  enlaceWa(cot: Cotizacion): string {
    const cliente = this.clientes().find((c) => c.ID === cot.ClienteID);
    return enlaceWhatsApp(cliente?.Telefono ?? '', this.mensaje(cot, cliente));
  }

  private mensaje(cot: Cotizacion, cliente?: Cliente): string {
    const lineas = cot.Items.map(
      (i) => `• ${i.Cantidad} x ${i.Descripcion}: ${formatearQuetzales(i.PrecioUnitario * i.Cantidad)}`,
    );
    const saludo = cliente ? `Hola ${cliente.Nombre},` : 'Hola,';
    return [
      `${saludo} tu cotización de SHAMA:`,
      ...lineas,
      `Total: ${formatearQuetzales(this.totalCot(cot))}`,
      `Válida hasta: ${cot.FechaExpiracion}`,
    ].join('\n');
  }

  marcarEnviada(cot: Cotizacion): void {
    // El anchor abre WhatsApp (deep-link); en paralelo transicionamos a "sent".
    if (cot.Estado !== 'draft') return;
    this.api.enviarCotizacion(cot.ID).subscribe({
      next: (actualizada) => this.reemplazar(actualizada),
      error: () => {},
    });
  }

  aceptar(cot: Cotizacion): void {
    this.api.aceptarCotizacion(cot.ID).subscribe({
      next: (actualizada) => this.reemplazar(actualizada),
      error: () => this.error.set('No se pudo aceptar la cotización.'),
    });
  }

  convertir(cot: Cotizacion): void {
    // Conversión de contado por defecto; el cobro/fiado se gestiona en Ventas.
    this.api.convertirCotizacion(cot.ID, false).subscribe({
      next: (venta) => {
        this.aviso.set(`Cotización convertida en venta por ${formatearQuetzales(venta.total_cent)}.`);
        this.reemplazar({ ...cot, Estado: 'converted_to_sale', VentaID: venta.venta.ID });
      },
      error: () => this.error.set('No se pudo convertir la cotización.'),
    });
  }

  private reemplazar(cot: Cotizacion): void {
    this.cotizaciones.update((lista) => lista.map((c) => (c.ID === cot.ID ? cot : c)));
  }
}
