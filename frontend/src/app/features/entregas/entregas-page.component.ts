import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';

import { ApiClient } from '../../core/services/api.client';
import { ItemPendiente } from '../../core/models/domain.models';

@Component({
  selector: 'app-entregas-page',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <h1>Entregas pendientes</h1>
    <p class="intro">Ítems vendidos bajo pedido (ADR-0012) que aún faltan por entregar.</p>

    @if (error()) {
      <p class="error">{{ error() }}</p>
    }

    @if (pendientes().length === 0) {
      <p>No hay entregas pendientes.</p>
    } @else {
      <table>
        <thead>
          <tr><th>Producto</th><th>Cantidad</th><th>Venta</th><th></th></tr>
        </thead>
        <tbody>
          @for (p of pendientes(); track p.ItemID) {
            <tr>
              <td>{{ p.Descripcion }}</td>
              <td>{{ p.Cantidad }}</td>
              <td class="venta">{{ p.VentaID }}</td>
              <td>
                <button type="button" [disabled]="enProceso().has(p.ItemID)" (click)="entregar(p)">
                  Marcar entregado
                </button>
              </td>
            </tr>
          }
        </tbody>
      </table>
      <p class="resumen">{{ total() }} ítems pendientes</p>
    }
  `,
  styles: `
    .intro { color: #666; }
    table { width: 100%; border-collapse: collapse; background: #fff; }
    th, td { text-align: left; padding: 0.5rem 0.75rem; border-bottom: 1px solid #e4e4e4; }
    td.venta { color: #666; font-size: 0.85rem; }
    .error { color: #b00020; }
    .resumen { color: #666; font-size: 0.9rem; }
  `,
})
export class EntregasPageComponent {
  private readonly api = inject(ApiClient);

  readonly pendientes = signal<ItemPendiente[]>([]);
  readonly enProceso = signal<Set<string>>(new Set());
  readonly error = signal<string | null>(null);

  readonly total = computed(() => this.pendientes().length);

  constructor() {
    this.cargar();
  }

  cargar(): void {
    this.api.listarPendientes().subscribe({
      next: (r) => this.pendientes.set(r.pendientes ?? []),
      error: () => this.error.set('No se pudieron cargar las entregas pendientes. ¿Está corriendo el backend?'),
    });
  }

  entregar(p: ItemPendiente): void {
    this.enProceso.update((s) => new Set(s).add(p.ItemID));
    this.error.set(null);
    this.api.entregarItem(p.VentaID, p.ItemID).subscribe({
      next: () => {
        this.pendientes.update((lista) => lista.filter((x) => x.ItemID !== p.ItemID));
        this.quitarProceso(p.ItemID);
      },
      error: () => {
        this.error.set('No se pudo marcar como entregado.');
        this.quitarProceso(p.ItemID);
      },
    });
  }

  private quitarProceso(itemId: string): void {
    this.enProceso.update((s) => {
      const copia = new Set(s);
      copia.delete(itemId);
      return copia;
    });
  }
}
