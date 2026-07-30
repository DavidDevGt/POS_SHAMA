import { ChangeDetectionStrategy, Component } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

@Component({
  selector: 'app-root',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  template: `
    <header class="barra">
      <span class="logo">POS SHAMA</span>
      <nav>
        <a routerLink="/ventas" routerLinkActive="activo">Ventas</a>
        <a routerLink="/cotizaciones" routerLinkActive="activo">Cotizaciones</a>
        <a routerLink="/inventario" routerLinkActive="activo">Inventario</a>
        <a routerLink="/clientes" routerLinkActive="activo">Clientes</a>
        <a routerLink="/entregas" routerLinkActive="activo">Entregas</a>
      </nav>
    </header>
    <main class="contenido">
      <router-outlet />
    </main>
  `,
  styles: `
    .barra {
      display: flex;
      align-items: center;
      gap: 2rem;
      padding: 0.75rem 1.25rem;
      background: var(--color-primario);
      color: #fff;
    }
    .logo { font-weight: 700; letter-spacing: 0.05em; }
    nav { display: flex; gap: 1rem; }
    nav a { color: #d9e8df; text-decoration: none; padding: 0.25rem 0.5rem; border-radius: 4px; }
    nav a.activo { background: rgba(255, 255, 255, 0.18); color: #fff; }
    .contenido { padding: 1.25rem; max-width: 60rem; margin: 0 auto; }
  `,
})
export class AppComponent {}
