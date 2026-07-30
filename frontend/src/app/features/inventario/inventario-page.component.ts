import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiClient } from '../../core/services/api.client';
import { Producto, formatearQuetzales } from '../../core/models/domain.models';

@Component({
  selector: 'app-inventario-page',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule],
  template: `
    <h1>Inventario</h1>

    <form [formGroup]="form" (ngSubmit)="crear()" class="alta">
      <input formControlName="nombre" placeholder="Nombre del producto" />
      <input formControlName="precioQ" type="number" step="0.01" min="0.01" placeholder="Precio (Q)" />
      <input formControlName="stock" type="number" min="0" placeholder="Stock" />
      <button type="submit" [disabled]="form.invalid || guardando()">Agregar</button>
    </form>

    @if (error()) {
      <p class="error">{{ error() }}</p>
    }

    @if (productos().length === 0) {
      <p>No hay productos todavía.</p>
    } @else {
      <table>
        <thead>
          <tr><th>Producto</th><th>Precio</th><th>Stock</th></tr>
        </thead>
        <tbody>
          @for (p of productos(); track p.ID) {
            <tr [class.agotado]="p.Stock === 0">
              <td>{{ p.Nombre }}</td>
              <td>{{ precio(p) }}</td>
              <td>{{ p.Stock }}</td>
            </tr>
          }
        </tbody>
      </table>
      <p class="resumen">{{ totalProductos() }} productos · {{ agotados() }} agotados</p>
    }
  `,
  styles: `
    .alta { display: flex; gap: 0.5rem; margin-bottom: 1rem; flex-wrap: wrap; }
    .alta input { padding: 0.4rem; }
    table { width: 100%; border-collapse: collapse; background: #fff; }
    th, td { text-align: left; padding: 0.5rem 0.75rem; border-bottom: 1px solid #e4e4e4; }
    .agotado td { color: #b00020; }
    .error { color: #b00020; }
    .resumen { color: #666; font-size: 0.9rem; }
  `,
})
export class InventarioPageComponent {
  private readonly api = inject(ApiClient);
  private readonly fb = inject(FormBuilder);

  readonly productos = signal<Producto[]>([]);
  readonly guardando = signal(false);
  readonly error = signal<string | null>(null);

  readonly totalProductos = computed(() => this.productos().length);
  readonly agotados = computed(() => this.productos().filter((p) => p.Stock === 0).length);

  readonly form = this.fb.nonNullable.group({
    nombre: ['', Validators.required],
    precioQ: [null as number | null, [Validators.required, Validators.min(0.01)]],
    stock: [0, [Validators.min(0)]],
  });

  constructor() {
    this.cargar();
  }

  precio(p: Producto): string {
    return formatearQuetzales(p.PrecioVenta);
  }

  cargar(): void {
    this.api.listarProductos().subscribe({
      next: (r) => this.productos.set(r.productos ?? []),
      error: () => this.error.set('No se pudo cargar el inventario. ¿Está corriendo el backend?'),
    });
  }

  crear(): void {
    const { nombre, precioQ, stock } = this.form.getRawValue();
    if (!nombre || precioQ == null) return;

    this.guardando.set(true);
    this.error.set(null);
    this.api
      .crearProducto({
        nombre,
        // La UI captura quetzales; el sistema opera en centavos enteros.
        precio_venta_cent: Math.round(precioQ * 100),
        stock,
      })
      .subscribe({
        next: (p) => {
          this.productos.update((lista) => [...lista, p]);
          this.form.reset({ nombre: '', precioQ: null, stock: 0 });
          this.guardando.set(false);
        },
        error: () => {
          this.error.set('No se pudo crear el producto.');
          this.guardando.set(false);
        },
      });
  }
}
