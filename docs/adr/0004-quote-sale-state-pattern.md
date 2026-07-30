# 0004. Modelar Cotización y Venta como entidades separadas (patrón Draft → Sale)

- **Estado**: Aceptada
- **Fecha**: 2026-07-19

## Contexto

Un requisito explícito del producto es poder generar cotizaciones que **no** se registren como venta ni afecten inventario/caja hasta ser confirmadas. La forma ingenua de resolver esto es una sola tabla "ventas" con un flag `es_cotizacion` — patrón que en la práctica genera bugs de reportes (cotizaciones que se cuelan en informes de ingresos) y complica las reglas de negocio (¿qué transiciones son válidas desde un flag booleano?).

## Decisión

Modelar `Cotizacion` y `Venta` como **entidades separadas**, con una máquina de estados explícita para la cotización (`draft → sent → accepted/expired → converted_to_sale`) y una operación de conversión que **copia** los ítems a una nueva `Venta`, sin mutar la cotización original.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| Tabla única `ordenes` con campo `tipo` (cotización/venta) y `estado` | Simplicidad aparente, pero mezcla dos conceptos con reglas de negocio e implicaciones fiscales/contables distintas; alto riesgo de que un reporte de ventas incluya cotizaciones por error de filtro. |
| Reserva de inventario al cotizar (como en e-commerce/flash sales) | Válido en otros dominios, pero no aporta valor en un POS de pyme donde la cotización es informativa, no un compromiso de stock; se descarta explícitamente para el MVP. |

## Consecuencias

**Positivas**
- Imposible que una cotización aparezca en reportes de ingresos por error de modelo de datos (no solo por filtro de query).
- Historial de lo cotizado se preserva intacto incluso después de convertir a venta (auditoría: "qué se ofreció" vs. "qué se vendió").
- Reglas de negocio explícitas por estado, más fáciles de testear que un booleano combinado con otros campos.

**Negativas / trade-offs aceptados**
- Dos tablas/entidades a mantener en vez de una — algo más de código de acceso a datos.
- La lógica de "conversión" es un punto único que debe mantenerse correcto (copia de ítems, precios, cliente) — se documenta y testea como caso crítico.

## Referencias

- `architecture/data-model.md` — diagrama de la máquina de estados.
- `IDEA.md` — sección "Patrón de datos: Draft → Sale".
