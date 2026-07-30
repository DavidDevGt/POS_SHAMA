import { Routes } from '@angular/router';

// Cada feature es lazy: el shell carga instantáneo y las pantallas se
// cachean por el service worker tras la primera visita.
export const routes: Routes = [
  { path: '', redirectTo: 'ventas', pathMatch: 'full' },
  {
    path: 'ventas',
    loadComponent: () => import('./features/ventas/ventas-page.component').then((m) => m.VentasPageComponent),
  },
  {
    path: 'cotizaciones',
    loadComponent: () =>
      import('./features/cotizaciones/cotizaciones-page.component').then((m) => m.CotizacionesPageComponent),
  },
  {
    path: 'inventario',
    loadComponent: () =>
      import('./features/inventario/inventario-page.component').then((m) => m.InventarioPageComponent),
  },
  {
    path: 'clientes',
    loadComponent: () =>
      import('./features/clientes/clientes-page.component').then((m) => m.ClientesPageComponent),
  },
  {
    path: 'entregas',
    loadComponent: () =>
      import('./features/entregas/entregas-page.component').then((m) => m.EntregasPageComponent),
  },
  { path: '**', redirectTo: 'ventas' },
];
