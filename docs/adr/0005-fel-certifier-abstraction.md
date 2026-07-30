# 0005. Abstraer la integración con el certificador FEL detrás de una interfaz propia

- **Estado**: Aceptada
- **Fecha**: 2026-07-19

## Contexto

Guatemala exige, desde 2023 y sin excepción por tamaño de negocio, que todo documento tributario se certifique vía FEL a través de un certificador autorizado por la SAT (INFILE, DIGIFACT, Megaprint, Guatefacturas, entre otros). Cada certificador tiene su propia API, formatos y condiciones comerciales. Acoplar el core del sistema directamente a la API de un certificador específico haría costoso cambiar de proveedor (por precio, soporte, o caída del servicio) y complicaría soportar más de un país en el futuro (expansión LATAM mencionada en `IDEA.md`).

## Decisión

Definir una **interfaz de dominio propia** (`CertificadorFEL` o equivalente) que exponga las operaciones necesarias (certificar DTE, consultar estado, anular), con una implementación concreta inicial para **INFILE**. El resto del sistema (módulo de Ventas) depende solo de la interfaz, nunca del SDK/API del proveedor directamente.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| Integrar el SDK de INFILE directamente en el módulo de Ventas | Más rápido a corto plazo, pero acopla lógica de negocio a un proveedor externo reemplazable — viola el principio de arquitectura de no acoplar el core a proveedores externos (`architecture/overview.md`). |
| Usar la app gratuita FEL de la SAT | No ofrece API programática apta para automatizar la emisión desde un POS — solo sirve para emisión manual de bajo volumen. |

## Consecuencias

**Positivas**
- Cambiar de certificador (por costo, soporte, o expansión a otro país) es un cambio localizado a una implementación, no una reescritura del módulo de Ventas.
- Facilita testing (se puede mockear el certificador en pruebas sin llamar a INFILE real).
- Prepara el sistema para eventual multi-país sin comprometerse a la lógica específica de un solo régimen desde el diseño.

**Negativas / trade-offs aceptados**
- Costo de diseño inicial de la interfaz sin conocer aún el detalle completo de la API real de INFILE (riesgo documentado en `architecture/overview.md`) — se mitiga con un spike técnico temprano contra el ambiente de pruebas antes de fijar la interfaz definitiva.
- El tipo de documento (FACT/FCAM/FPEQ) depende del régimen fiscal del negocio (`ConfiguracionFiscal`), no de la transacción — esta regla vive en el módulo de Ventas, no en la interfaz del certificador, para mantener la interfaz genérica entre proveedores.

## Referencias

- `glossary.md` — definiciones de FEL, DTE, certificador, FACT/FCAM/FPEQ.
- `architecture/data-model.md` — entidad `DTE` y estado `pendiente_certificacion`.
