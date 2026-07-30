# 0011. Certificar los DTE de forma asíncrona — la venta nunca espera al certificador

- **Estado**: Aceptada
- **Fecha**: 2026-07-20

## Contexto

Dos requisitos del sistema entran en conflicto directo:

1. **Legal:** toda venta debe generar un DTE certificado por un tercero autorizado, lo cual exige una llamada por internet al certificador ([ADR-0005](0005-fel-certifier-abstraction.md)).
2. **Operativo:** la venta debe poder completarse sin internet — es el requisito fundacional del producto ([ADR-0003](0003-offline-first-data-strategy.md)).

Un diseño síncrono (cobrar solo cuando el certificador responde) satisface el primero sacrificando el segundo: cada caída de red o del certificador detendría la caja. El conflicto obliga a decidir cuál de los dos tiempos se desacopla del otro.

## Decisión

La certificación es **asíncrona y responsabilidad exclusiva del backend**. La venta se completa localmente en el dispositivo y queda en estado `pendiente_certificacion`; al sincronizar, el backend solicita la certificación al certificador, con reintentos, y la venta pasa a certificada cuando llega la respuesta válida. El cliente recibe su comprobante fiscal (XML + PDF) en cuanto existe — típicamente segundos después si hay red, o al reconectar si no la hay.

Esto aplica siempre, no solo offline: incluso con internet, el flujo de cobro no bloquea esperando al certificador. La disponibilidad de la caja nunca depende de la disponibilidad de un tercero.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| Certificación síncrona (la venta no se completa sin DTE) | Convierte cada caída de red o del certificador en una caja detenida — viola el requisito fundacional del producto. Es el diseño de la mayoría de facturadores web, y es exactamente lo que este producto existe para evitar. |
| Certificar directamente desde el dispositivo POS cuando hay red | Requeriría replicar las credenciales del certificador a cada dispositivo — un secreto legal-crítico en el eslabón menos protegible del sistema (ver `architecture/security.md`). Además duplicaría la lógica de reintentos y estado en cliente y backend. |
| Cola de mensajería dedicada (Kafka/RabbitMQ) para las certificaciones pendientes | Resuelve un problema de escala que una pyme no tiene. El estado `pendiente_certificacion` sobre Postgres, procesado por el backend, es la versión mínima del mismo patrón; una cola formal puede introducirse después sin cambiar el contrato del dominio. |

## Consecuencias

**Positivas**
- La caja nunca se detiene por causas externas: ni la red, ni el certificador, ni la SAT están en el camino crítico del cobro.
- Las credenciales del certificador viven solo en el backend — la superficie de exposición del secreto más sensible del sistema es mínima.
- Los reintentos, la idempotencia y el manejo de errores del certificador se implementan una sola vez, en un solo lugar.

**Negativas / trade-offs aceptados**
- Existe una ventana en la que una venta legalmente ocurrió pero su DTE aún no existe. La SAT impone plazos de emisión: una desconexión prolongada puede convertir el diferimiento en incumplimiento. Mitigación: monitoreo de antigüedad de ventas `pendiente_certificacion` con alerta al negocio; el umbral exacto se fija con base en la normativa vigente al implementar (riesgo registrado en `architecture/overview.md`).
- El comprobante entregado en el momento de una venta offline es provisional (ticket sin número de autorización SAT); el documento fiscal llega después, típicamente por WhatsApp. Requiere comunicarlo bien en la UX para no generar desconfianza.
- Una venta puede fallar la certificación por datos inválidos (ej. NIT del cliente mal digitado) cuando el empleado ya no está frente al cliente — se necesita un flujo de corrección/reintento visible, no solo un log.
- Si el régimen fiscal cambió entre la venta y su certificación, debe certificarse con el régimen vigente al momento de la venta ([ADR-0009](0009-fiscal-regime-as-business-config.md)) — caso borde que exige guardar el contexto fiscal junto con la venta pendiente.

## Referencias

- `architecture/data-model.md` — estado `pendiente_certificacion` y notas de sincronización.
- `architecture/security.md` — credenciales del certificador como secreto exclusivo de backend.
- [ADR-0003](0003-offline-first-data-strategy.md), [ADR-0005](0005-fel-certifier-abstraction.md) — las dos decisiones cuyo conflicto resuelve esta ADR.
