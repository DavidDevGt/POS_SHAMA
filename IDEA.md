# POS SHAMA

Sistema POS simple para pequeños negocios, enfocado inicialmente en Guatemala (con potencial de expansión a LATAM). Prioriza rapidez de uso, funcionamiento sin internet en el punto de venta, y comunicación directa con el cliente vía WhatsApp.

## Problema

Los negocios pequeños necesitan un sistema que:
- Registre ventas rápido, sin fricción, sin conocimientos contables.
- Permita generar **cotizaciones** sin que eso cuente como una venta ni afecte inventario/caja.
- Se comunique con el cliente por el canal que ya usa (WhatsApp), no por email o portales separados.
- Cumpla con la facturación electrónica obligatoria (FEL/SAT) sin que el usuario tenga que pensar en eso.
- Siga funcionando si se corta el internet en medio de una venta.

## Funcionalidades núcleo (MVP)

- Registro de ventas (cobro rápido, multi-item, multi-forma de pago).
- Inventario básico (stock, costos, categorías).
- **Cotizaciones**: documento independiente de la venta, con vigencia, que no descuenta stock ni aparece en reportes de ingresos hasta que se confirma.
- Conversión de cotización → venta sin re-digitar datos.
- Gestión de fiado/crédito informal (muy usado en el mercado LATAM).
- Catálogo compartible y envío de cotizaciones/recibos por WhatsApp (deep-link `wa.me`, sin costo de API al inicio).
- Facturación electrónica FEL integrada (Guatemala).

## Patrón de datos: Draft → Sale

Estado explícito en vez de una sola tabla de "ventas":

```
Cotizacion (draft) → [sin efecto en stock/caja]
      ↓ conversión (copia ítems, no re-digita)
Venta (confirmada) → [descuenta stock, entra a caja y reportes]
```

Estados sugeridos: `draft → sent → accepted/expired → converted_to_sale`.
No se implementa reserva de inventario en el MVP (la cotización es informativa hasta confirmarse).

## Especificidad Guatemala

### FEL (Factura Electrónica en Línea) — obligatorio desde 2023, todo NIT activo
- Flujo: tu sistema genera el documento → se envía a un **certificador autorizado** → certificador firma/valida contra SAT → se entrega XML + PDF al cliente.
- Tipos de documento a soportar:
  - `FACT` — factura normal (régimen general)
  - `FCAM` — factura cambiaria (ventas a crédito / fiado)
  - `FPEQ` — factura de pequeño contribuyente
- El módulo de facturación debe diseñarse detrás de una **interfaz abstracta de certificador** (no acoplar directo a un proveedor).
- Certificador por defecto sugerido: **INFILE** (API robusta, el más usado en el mercado GT). Alternativas: DIGIFACT, Megaprint, Guatefacturas.

### Régimen fiscal del negocio (configuración, no por transacción)
- **Pequeño Contribuyente**: 5% sobre ingresos brutos, tope ~Q465,381/año, emite `FPEQ`, exento de ISR/ISO.
- **Régimen General**: emite `FACT`/`FCAM`, IVA acreditable para el cliente.
- El tipo de documento fiscal se deriva de la configuración del negocio, no de cada venta individual.

### Pagos
- **Recurrente** por defecto (sin costo de afiliación, setup rápido, pensado para pymes).
- Alternativas: NeoNet/VisaNet (Cybersource) o BAC Credomatic para negocios con afiliación bancaria formal.
- Regla de seguridad: **nunca tocar el número de tarjeta (PAN) directamente** — usar tokenización del procesador para quedar fuera de alcance de PCI DSS.

### WhatsApp
- MVP: botón "Enviar por WhatsApp" con deep-link `wa.me/<telefono>?text=...` — gratis, sin fricción.
- Futuro (si se necesita automatizar recordatorios/confirmaciones): WhatsApp Business API vía un BSP (360dialog, Twilio, CRMWhata, Beex).

## Tech stack

| Capa | Elección | Por qué |
|---|---|---|
| Backend | **Go** (Gin o Fiber) | Compilado, rápido, tipado, dependencias mínimas → menor superficie de ataque que Node. Buen balance velocidad/seguridad/rendimiento para un sistema que maneja dinero. |
| Base de datos | **PostgreSQL** (nube) + **SQLite local** | Postgres como fuente de verdad; SQLite en el dispositivo del punto de venta para que el cobro no dependa de tener internet. |
| Sincronización offline | **PowerSync** (o ElectricSQL) | Sync bidireccional Postgres↔SQLite, resolución de conflictos automática, soporta Angular vía adaptadores TanStack DB. |
| Frontend | **Angular** (standalone components + Signals) | TypeScript obligatorio (menos errores en lógica fiscal), Reactive Forms maduro para pantallas de facturación/cotización con muchos campos, soporte PWA de primera clase (`@angular/pwa`), encaja con el perfil de dominio regulado (FEL/SAT). |
| Offline / PWA | `@angular/pwa` (service worker + manifest) | Configuración oficial con un comando, evita reinventar caching manual. |
| Facturación | Interfaz abstracta → certificador FEL (INFILE por defecto) | Permite cambiar de certificador sin tocar el core del sistema. |
| Pagos | Recurrente (tokenizado) | Fuera de alcance PCI DSS, apto para pymes. |
| Mensajería | Deep-link `wa.me` (MVP) → WhatsApp Business API (futuro) | Cero costo y cero fricción para arrancar. |

## Decisiones de seguridad

- No almacenar nunca datos de tarjeta (PAN) — delegar 100% a la pasarela tokenizada.
- Autenticación con usuario único por empleado (requisito típico de buenas prácticas POS, no solo PCI).
- El dispositivo/POS no debe usarse para navegación general (reduce superficie de ataque).

## Próximos pasos

- [ ] Definir esquema de datos inicial (Producto, Cliente, Cotizacion, Venta, Usuario, ConfiguracionNegocio).
- [ ] Diseñar la interfaz del módulo de facturación (abstracción del certificador FEL).
- [ ] Estructura inicial de carpetas (Go backend + Angular frontend + Postgres/SQLite).
- [ ] Prototipo del flujo cotización → venta → WhatsApp.
- [ ] Evaluar PowerSync vs ElectricSQL con una prueba de sync real.
