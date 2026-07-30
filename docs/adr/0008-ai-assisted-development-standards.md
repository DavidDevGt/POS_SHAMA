# 0008. Estándares para el uso de IA en el proceso de desarrollo del proyecto

- **Estado**: Aceptada
- **Fecha**: 2026-07-19

## Contexto

Gran parte del diseño de este sistema (research de stack, arquitectura, esta misma documentación) se produjo con asistencia de IA (Claude Code), y se espera que la implementación continúe así. A diferencia de las ADRs anteriores (decisiones sobre el sistema), esta ADR documenta una decisión de **proceso**: cómo el equipo usa IA al construir POS SHAMA, para evitar los riesgos ya identificados en la práctica de adopción de IA en ingeniería de software (fuente: serie de posts "AI Adoption" analizada para esta documentación — ver Referencias).

De esos posts se extraen cuatro ideas aplicables directamente a este proyecto:

1. **Los tokens son combustible, no moneda** — el costo de un modelo no es lo mismo que su costo real para la tarea; un modelo "caro" no es necesariamente ineficiente si es el único que resuelve la tarea con la calidad requerida.
2. **La IA amplifica, no arregla** — sobre una base de buenas prácticas, la IA multiplica el resultado; sobre una base descuidada, multiplica los bugs y la deuda técnica.
3. **La adopción organizacional y la adopción personal son procesos distintos** — que exista la herramienta no garantiza que cada persona la use con criterio; se necesita un marco explícito de competencias individuales (framework 4D: Delegation, Description, Discernment, Diligence).
4. **La IA ya actúa como "cliente" que pre-filtra antes que el humano** (agentes de compra, GEO/AEO) — relevante para este proyecto porque POS SHAMA incluye un catálogo público compartible (ver `IDEA.md`), que en el futuro podría ser consumido no solo por personas sino por agentes de compra.

## Decisión

Adoptar los siguientes estándares de proceso para el desarrollo de POS SHAMA:

**Selección de modelo (combustible, no moneda)**
- Elegir el modelo de IA según la complejidad real de la tarea (ej. un modelo liviano para boilerplate/CRUD repetitivo, uno más capaz para diseño de la lógica fiscal FEL o revisión de seguridad de pagos), no automáticamente el más barato disponible.
- No medir el éxito de la adopción de IA por "tokens ahorrados" sino por valor entregado vs. costo — evaluar si el resultado justifica el gasto, no minimizar el gasto por sí mismo.

**Amplificación, no sustitución de disciplina de ingeniería**
- Todo código generado con asistencia de IA pasa por el mismo estándar de revisión que código escrito a mano — sin excepción por "lo hizo la IA".
- No se usa IA como sustituto de especificar bien un problema (tests, criterios de aceptación, ADRs como esta). La calidad de lo que se le pide a la IA determina la calidad de lo que amplifica.
- Áreas de alto riesgo del sistema (cálculo fiscal FEL, manejo de pagos, migraciones de base de datos) requieren revisión humana explícita del resultado generado por IA antes de integrarse, no solo pruebas automatizadas.

**Competencia individual del equipo (framework 4D aplicado)**
- *Delegation*: antes de pedirle una tarea a la IA, decidir explícitamente si es una tarea que debe resolver una persona (decisiones de producto, juicio sobre trade-offs de negocio) o que puede delegarse (generación de código repetitivo, primer borrador de documentación).
- *Description*: las instrucciones a la IA sobre este proyecto deben ser específicas y con contexto real del dominio (régimen fiscal, restricciones de FEL, modelo de datos) — no prompts genéricos que ignoren las decisiones ya documentadas en este `docs/`.
- *Discernment*: todo resultado de IA (código, documentación, decisiones de arquitectura sugeridas) se evalúa críticamente contra estas ADRs antes de aceptarse — no se asume correcto por default.
- *Diligence*: quien integra un cambio asistido por IA es responsable de ese cambio, igual que si lo hubiera escrito a mano — "lo generó la IA" no es una defensa válida ante un bug o una factura mal emitida.

**Legibilidad para agentes (forward-looking, no bloqueante para el MVP)**
- El catálogo público compartible (`IDEA.md`, funcionalidad de WhatsApp) debe mantener datos de producto estructurados y consistentes (nombre, precio, disponibilidad) desde el modelo de datos, de forma que si en el futuro se expone a agentes de compra automatizados, no requiera un rediseño — sin invertir en esto activamente hasta que haya una necesidad real.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| No documentar estándares de uso de IA (dejarlo a criterio ad-hoc de cada sesión de desarrollo) | El riesgo identificado en la investigación es justamente que sin un estándar explícito, la IA amplifica lo que ya existe — incluyendo la falta de disciplina. Documentarlo aquí lo hace parte de la misma disciplina arquitectónica que el resto del sistema. |
| Prohibir o limitar fuertemente el uso de IA en el desarrollo | Contradice cómo se construyó el proyecto hasta ahora y descarta el valor real demostrado (este mismo `docs/`); el riesgo no es usar IA, es usarla sin discernimiento. |

## Consecuencias

**Positivas**
- Reduce el riesgo de que código o decisiones generadas por IA se integren sin el mismo nivel de escrutinio que el resto del sistema.
- Da un criterio explícito para elegir modelo/herramienta por tarea, evitando tanto el sobre-gasto como el uso de un modelo insuficiente para tareas críticas (fiscal, pagos).
- Dinero y esfuerzo se miden en valor entregado, no en minimizar tokens — coherente con la prioridad del proyecto de "correcto" sobre "barato" en las áreas críticas (ver `architecture/overview.md`, atributos de calidad).

**Negativas / trade-offs aceptados**
- Añade fricción deliberada (revisión humana obligatoria) donde la IA sola sería más rápida — aceptado porque el dominio (dinero, impuestos) no tolera el riesgo de errores no revisados.
- Requiere que quien use IA en este proyecto conozca esta ADR y el resto de `docs/` — no es un estándar autoaplicable sin lectura previa.

## Referencias

- Serie de posts "AI Adoption" (Grubhart, 2026): "Los tokens no son las monedas de la IA", "Tu cliente más importante ya no es humano", "No. La IA nunca te hará 20x más eficiente", "Adoptar a nivel organizacional sin olvidarse del nivel personal".
- Framework 4D for AI Fluency (Dakan & Feller, referenciado en el post de adopción organizacional/personal).
