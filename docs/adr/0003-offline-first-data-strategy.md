# 0003. Estrategia de datos offline-first: PostgreSQL + SQLite + PowerSync

- **Estado**: Aceptada
- **Fecha**: 2026-07-19

## Contexto

Un POS que se detiene cuando falla el internet no cumple el requisito central del producto ("Siga funcionando si se corta el internet en medio de una venta"). Se necesita que el dispositivo del punto de venta tenga una base de datos local como fuente de verdad para la UI, con sincronización hacia un backend centralizado cuando hay conexión.

## Decisión

- **PostgreSQL** como fuente de verdad central en la nube.
- **SQLite local** en cada dispositivo POS como fuente de verdad para la UI (lecturas y escrituras con latencia cero).
- **PowerSync** como motor de sincronización bidireccional Postgres ↔ SQLite, con resolución de conflictos automática.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| Solo PostgreSQL, sin capa local (arquitectura request-response tradicional) | No cumple el requisito no-negociable de operar sin internet en el punto de venta. |
| IndexedDB en el navegador con sincronización propia (custom) | Reinventa un motor de conflict resolution ya resuelto por herramientas existentes; alto riesgo de bugs de consistencia de datos financieros. |
| ElectricSQL en vez de PowerSync | Alternativa válida y equivalente en concepto (bridge Postgres↔SQLite); se elige PowerSync como opción por defecto por mayor cobertura de backends (Postgres GA, MySQL, MongoDB, SQL Server) y por ser la opción con más tracción documentada al momento de decidir. Reevaluable — ver riesgo abierto en `architecture/overview.md`. |

## Consecuencias

**Positivas**
- El flujo de venta nunca depende de tener conexión activa.
- UI de lectura instantánea (sin spinners de carga) al consultar contra SQLite local.
- Un mismo negocio con múltiples dispositivos/sucursales converge eventualmente a un estado consistente sin trabajo manual.

**Negativas / trade-offs aceptados**
- Complejidad operativa adicional (un componente más en la infraestructura: el servicio de sync).
- Operaciones que requieren autoridad externa en tiempo real (certificación FEL, ver [ADR-0005](0005-fel-certifier-abstraction.md)) no pueden completarse offline — se maneja con un estado intermedio (`pendiente_certificacion`) documentado en `architecture/data-model.md`.
- Sin validar aún en un escenario real de conflicto (dos dispositivos editando el mismo producto offline simultáneamente) — riesgo abierto, requiere prueba de concepto antes de comprometerse totalmente en producción.

## Referencias

- `architecture/data-model.md` — notas de sincronización offline.
- `architecture/overview.md` — riesgo abierto sobre PowerSync/ElectricSQL.
