# 0007. Empezar con deep-link `wa.me`, no con WhatsApp Business API

- **Estado**: Aceptada
- **Fecha**: 2026-07-19

## Contexto

WhatsApp es el canal de comunicación preferido por el mercado objetivo (más de 530M de usuarios activos en LATAM, ~72% del comercio conversacional de la región pasa por WhatsApp). Existen dos niveles de integración: enlaces `wa.me` con mensaje prellenado (gratis, manual) y WhatsApp Business API vía un proveedor certificado por Meta/BSP (automatizable, con costo por conversación fuera de las primeras 1,000/mes).

## Decisión

El MVP usa **deep-links `wa.me/<telefono>?text=<mensaje>`** para compartir catálogo, cotizaciones y recibos. La integración con WhatsApp Business API queda deliberadamente fuera de alcance hasta que exista una necesidad concreta de automatización (recordatorios de cobro, confirmaciones sin intervención humana).

## Alternativas consideradas

| Opción | Por qué no se eligió (por ahora) |
|---|---|
| WhatsApp Business API desde el día uno (360dialog, Twilio, CRMWhata, etc.) | Costo recurrente y complejidad de integración (BSP, plantillas aprobadas por Meta) no se justifican antes de validar el producto; el valor percibido por el usuario con un simple deep-link cubre la mayoría de los casos de uso iniciales (compartir catálogo/cotización/recibo). |

## Consecuencias

**Positivas**
- Costo cero de mensajería en el MVP.
- Cero fricción de integración — no depende de aprobación de Meta ni de un BSP externo.
- Cubre el caso de uso principal: el empleado comparte, el cliente responde por WhatsApp normal.

**Negativas / trade-offs aceptados**
- No hay automatización real (recordatorios de pago, confirmaciones sin intervención humana) — sigue siendo un flujo manual iniciado por el empleado.
- No hay tracking programático de si el cliente vio o respondió el mensaje.
- Migrar a WhatsApp Business API más adelante implica un rediseño de esta pieza (no es una extensión trivial del deep-link) — trade-off aceptado conscientemente a cambio de velocidad inicial.

## Referencias

- Investigación de proveedores WhatsApp Business API LATAM/Guatemala en la conversación de research previa.
