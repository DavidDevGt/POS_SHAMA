# Documentación de arquitectura — POS SHAMA

Este directorio contiene la documentación de arquitectura del proyecto, siguiendo una estructura ligera inspirada en [arc42](https://arc42.org/) y el modelo [C4](https://c4model.com/) para las vistas, y el formato [MADR](https://adr.github.io/madr/) para las decisiones de arquitectura (ADR).

La visión de producto y el contexto de negocio viven en [`IDEA.md`](../IDEA.md) (raíz del repo). Esta carpeta documenta el razonamiento detrás del sistema: no solo qué se decidió, sino por qué, qué alternativas se descartaron y qué se sacrificó a cambio.

## Índice

**Punto de entrada:**

- [architecture/overview.md](architecture/overview.md) — **documento maestro de arquitectura**: visión, problema, restricciones, principios, flujos, componentes, riesgos, trade-offs, roadmap y stack. Léelo primero; el resto de documentos son profundizaciones.

**Profundizaciones:**

- [architecture/data-model.md](architecture/data-model.md) — modelo del dominio (conceptos, no tablas) y la máquina de estados Cotización → Venta.
- [architecture/security.md](architecture/security.md) — modelo de amenazas y decisiones de seguridad (PCI, FEL, offline).
- [testing.md](testing.md) — estrategia de testing: qué prueba cada nivel (unitario, integración, frontend) y por qué.
- [adr/](adr/) — registro de decisiones de arquitectura (una por archivo, numeradas).
- [glossary.md](glossary.md) — términos de dominio (FEL, DTE, régimen fiscal, etc.) para evitar ambigüedad en el resto de la documentación.

## Principios editoriales de esta documentación

Todo documento aquí sigue el mismo orden de razonamiento: **problema → contexto → restricciones → principios → alternativas → decisión → consecuencias → tecnología** — nunca al revés. Ninguna herramienta se justifica por ser popular; se justifica por el principio que satisface. Toda decisión expone sus trade-offs. Si al escribir una afirmación importante el lector no puede responder "¿por qué?", falta texto.

## Cómo agregar una nueva ADR

1. Copia [`adr/template.md`](adr/template.md) a `adr/000N-titulo-corto.md`.
2. Numera secuencialmente — nunca reutilices un número, aunque la ADR quede `Rechazada` o `Reemplazada`.
3. Una ADR nunca se edita para cambiar la decisión — se crea una nueva que la reemplaza y se enlazan ambas (`Reemplazada por` / `Reemplaza a`).

## Estado de la documentación

Este set de documentos refleja las decisiones tomadas en la fase de diseño inicial (pre-código). Es un punto de partida, no un contrato inmutable — se espera que evolucione conforme el equipo aprenda del dominio (especialmente la integración FEL, donde el detalle técnico real solo se conoce al implementar contra el certificador).
