import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiClient } from '../../core/services/api.client';
import { Cliente } from '../../core/models/domain.models';

@Component({
  selector: 'app-clientes-page',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule],
  template: `
    <h1>Clientes</h1>

    <form [formGroup]="form" (ngSubmit)="crear()" class="alta">
      <input formControlName="nombre" placeholder="Nombre" />
      <input formControlName="telefono" placeholder="Teléfono (WhatsApp)" />
      <input formControlName="nit" placeholder="NIT (opcional, def. CF)" />
      <button type="submit" [disabled]="form.invalid || guardando()">Agregar</button>
    </form>

    @if (error()) {
      <p class="error">{{ error() }}</p>
    }

    @if (clientes().length === 0) {
      <p>No hay clientes todavía.</p>
    } @else {
      <table>
        <thead>
          <tr><th>Nombre</th><th>Teléfono</th><th>NIT</th></tr>
        </thead>
        <tbody>
          @for (c of clientes(); track c.ID) {
            <tr>
              <td>{{ c.Nombre }}</td>
              <td>{{ c.Telefono || '—' }}</td>
              <td>{{ c.NIT || 'CF' }}</td>
            </tr>
          }
        </tbody>
      </table>
      <p class="resumen">{{ total() }} clientes</p>
    }
  `,
  styles: `
    .alta { display: flex; gap: 0.5rem; margin-bottom: 1rem; flex-wrap: wrap; }
    .alta input { padding: 0.4rem; }
    table { width: 100%; border-collapse: collapse; background: #fff; }
    th, td { text-align: left; padding: 0.5rem 0.75rem; border-bottom: 1px solid #e4e4e4; }
    .error { color: #b00020; }
    .resumen { color: #666; font-size: 0.9rem; }
  `,
})
export class ClientesPageComponent {
  private readonly api = inject(ApiClient);
  private readonly fb = inject(FormBuilder);

  readonly clientes = signal<Cliente[]>([]);
  readonly guardando = signal(false);
  readonly error = signal<string | null>(null);

  readonly total = computed(() => this.clientes().length);

  readonly form = this.fb.nonNullable.group({
    nombre: ['', Validators.required],
    telefono: [''],
    nit: [''],
  });

  constructor() {
    this.cargar();
  }

  cargar(): void {
    this.api.listarClientes().subscribe({
      next: (r) => this.clientes.set(r.clientes ?? []),
      error: () => this.error.set('No se pudo cargar la lista de clientes. ¿Está corriendo el backend?'),
    });
  }

  crear(): void {
    const { nombre, telefono, nit } = this.form.getRawValue();
    if (!nombre) return;

    this.guardando.set(true);
    this.error.set(null);
    this.api
      .crearCliente({
        nombre,
        telefono: telefono || undefined,
        nit: nit || undefined,
      })
      .subscribe({
        next: (c) => {
          this.clientes.update((lista) => [...lista, c]);
          this.form.reset({ nombre: '', telefono: '', nit: '' });
          this.guardando.set(false);
        },
        error: () => {
          this.error.set('No se pudo crear el cliente.');
          this.guardando.set(false);
        },
      });
  }
}
