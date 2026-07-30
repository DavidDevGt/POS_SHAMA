# 0006. Nunca manejar el PAN directamente — tokenización vía pasarela de pago

- **Estado**: Aceptada
- **Fecha**: 2026-07-19

## Contexto

Cualquier sistema que reciba, transmita o almacene el número de tarjeta (PAN) queda dentro del alcance de PCI DSS, con requisitos pesados (auditorías periódicas, cifrado de datos de tarjeta, segmentación de red, contraseñas complejas de 12+ caracteres desde la versión 2025 del estándar). Para un proyecto nuevo y un equipo chico, cumplir PCI DSS como sistema en alcance completo es una carga desproporcionada frente al valor que aporta construir esa pieza en casa.

## Decisión

El sistema **nunca recibe, transmite ni almacena el PAN**. Todo cobro con tarjeta se delega a una pasarela de pago tokenizada (Recurrente por defecto para Guatemala; alternativas NeoNet/VisaNet o BAC Credomatic). El sistema solo persiste el token/referencia de transacción devuelto por la pasarela.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| Procesar tarjetas directamente contra una red de pago (integración de bajo nivel) | Pondría al sistema en alcance PCI DSS completo — costo de cumplimiento y riesgo de reputación injustificados para el caso de uso. |
| Pasarela sin tokenización (solo redirect sin guardar nada) | Válido en teoría, pero las pasarelas modernas evaluadas (Recurrente, NeoNet sobre Cybersource) ya ofrecen tokenización nativa sin costo adicional — no hay razón para no aprovecharla. |

## Consecuencias

**Positivas**
- El sistema queda fuera del alcance pesado de PCI DSS desde el diseño, no como parche posterior.
- Si un dispositivo POS se pierde o es comprometido, no hay datos de tarjeta que exponer (ver `architecture/security.md`).
- Menor superficie de auditoría y menor riesgo legal para el negocio que use el sistema.

**Negativas / trade-offs aceptados**
- Dependencia funcional de la disponibilidad de la pasarela externa para cobros con tarjeta (no aplica a efectivo/fiado, que sí funcionan 100% offline).
- Costos de transacción de la pasarela son un costo variable del negocio, no evitable construyendo la pieza "en casa".

## Referencias

- `architecture/security.md` — modelo de amenazas y alcance PCI.
- Investigación de pasarelas de pago Guatemala (Recurrente, NeoNet/VisaNet, BAC Credomatic) en la conversación de research previa.
