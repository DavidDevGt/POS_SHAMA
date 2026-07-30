# 0010. Modelar el fiado como Venta con saldo pendiente, no como cotización ni estado intermedio

- **Estado**: Aceptada
- **Fecha**: 2026-07-20

## Contexto

El fiado (crédito informal: el cliente se lleva el producto y paga después) es práctica cotidiana del comercio minorista LATAM y un requisito núcleo del producto. La pregunta de diseño: ¿qué **es** un fiado en el modelo del dominio? Hay tres candidatos intuitivos — una cotización aceptada pero no pagada, un tercer concepto entre cotización y venta, o una venta a la que le falta cobro.

El primer principio que resuelve la ambigüedad: **el inventario nunca miente**. En un fiado el producto ya salió del negocio; cualquier modelo donde el stock no se descuenta en ese momento produce un inventario ficticio. Eso descarta modelarlo como cotización. Y fiscalmente el fiado tampoco es ambiguo: es una venta a crédito, para la cual la SAT tiene un documento específico (`FCAM`, factura cambiaria).

## Decisión

Un fiado es una **Venta** normal: descuenta stock al confirmarse, entra a reportes y genera su DTE (`FCAM` bajo Régimen General). Lo que lo distingue es el estado de cobro: la entidad `Pago` admite múltiples registros por venta, y el **saldo pendiente se deriva** (`total − Σ pagos`), no se almacena como campo editable. Un abono de fiado es simplemente un `Pago` más.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| Modelar el fiado como cotización aceptada hasta que se pague | El producto ya salió: el stock del sistema mentiría, y la venta no aparecería en reportes de lo vendido. Confunde intención (cotización) con compromiso cumplido a medias (cobro pendiente). |
| Crear una tercera entidad intermedia ("Pedido" / "CuentaAbierta") entre Cotización y Venta | Añade un concepto que el dominio no exige: el fiado no tiene reglas propias de inventario ni fiscales distintas de una venta — solo difiere en el cobro, y eso ya lo modela `Pago`. Una entidad `CuentaPorCobrar` explícita puede aparecer después si el reporting lo pide, como vista derivada, sin cambiar el modelo. |
| Almacenar `saldo_pendiente` como campo en la Venta | Un dato derivable que se almacena es un dato que puede divergir de su fuente — especialmente con sincronización offline, donde un abono registrado en un dispositivo y el campo actualizado en otro pueden entrar en conflicto. Derivarlo de los pagos elimina la clase entera de bugs de descuadre. |

## Consecuencias

**Positivas**
- El inventario y los reportes de ventas reflejan la realidad física del negocio en todo momento, con o sin cobros pendientes.
- El abono de fiado reutiliza el flujo y la entidad de `Pago` existentes — cero conceptos nuevos para el usuario y para el código.
- La distinción contable importante queda expresable por consulta: lo **vendido** (ventas) vs. lo **cobrado** (pagos) — la base del reporte de cuentas por cobrar.

**Negativas / trade-offs aceptados**
- Los reportes deben ser explícitos sobre qué muestran (ingresos devengados vs. efectivo recibido); si solo se muestra "ventas del día", el dueño puede confundir vendido con cobrado. Es un costo de UX de reporting, no del modelo.
- Calcular saldos por cliente requiere agregar sobre pagos en vez de leer un campo — costo de cómputo irrelevante al volumen de una pyme, aceptado a cambio de la consistencia.
- El fiado emite `FCAM` en el momento de la venta, no del cobro final — correcto legalmente, pero implica que anular un fiado incobrable requiere nota de crédito, no un simple borrado. Se documentará al implementar anulaciones.

## Referencias

- `glossary.md` — Fiado, FCAM.
- `architecture/data-model.md` — entidades `Venta` y `Pago`.
- [ADR-0004](0004-quote-sale-state-pattern.md) — la frontera Cotización/Venta que este ADR respeta.
- [ADR-0009](0009-fiscal-regime-as-business-config.md) — derivación del tipo de documento (FCAM para crédito).
