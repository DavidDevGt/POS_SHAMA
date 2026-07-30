# 0002. Usar Angular como framework de frontend

- **Estado**: Aceptada
- **Fecha**: 2026-07-19

## Contexto

El frontend es una PWA que debe: (a) funcionar offline en el punto de venta, (b) manejar formularios complejos con validación fiscal (cotización, venta, facturación FEL), y (c) mantenerse consistente y auditable en un dominio regulado. La decisión inicial había sido React; se reevaluó explícitamente a pedido de negocio.

## Decisión

Usar **Angular** (standalone components + Signals) como framework de frontend, con `@angular/pwa` para la capa offline/service worker.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| React | Mayor bolsa de talento y ecosistema, pero requiere ensamblar manualmente piezas que Angular trae de fábrica (formularios reactivos robustos, soporte PWA oficial, estructura de DI) — más decisiones arbitrarias para un equipo chico en un dominio regulado. |
| Vue | Curva de aprendizaje baja, pero menor tracción en aplicaciones empresariales/reguladas y menor garantía de soporte a largo plazo comparado con Angular LTS. |

## Consecuencias

**Positivas**
- TypeScript obligatorio en todo el framework reduce errores en lógica fiscal (tipos de documento, cálculo de IVA).
- Reactive Forms maduro, apto para pantallas de facturación/cotización con muchas validaciones cruzadas.
- Soporte PWA de primera parte (`@angular/pwa`) acelera la implementación offline sin reinventar caching.
- PowerSync es compatible con Angular vía adaptadores TanStack DB — no bloquea la estrategia de datos offline-first ([ADR-0003](0003-offline-first-data-strategy.md)).
- Perfil de framework alineado con dominios regulados (finanzas, gobierno) — coherente con los requisitos de FEL/SAT.

**Negativas / trade-offs aceptados**
- Bolsa de talento más chica que React (~1:2 en mercados grandes) — riesgo a mitigar si se necesita contratar rápido.
- Mayor peso conceptual inicial (DI, módulos/standalone, RxJS/Signals) para desarrolladores nuevos en Angular.

## Referencias

- Comparación detallada Angular vs React en la conversación de research previa (rendimiento, PWA, PowerSync).
