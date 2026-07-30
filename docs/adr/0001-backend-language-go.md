# 0001. Usar Go como lenguaje de backend

- **Estado**: Aceptada
- **Fecha**: 2026-07-19

## Contexto

El backend maneja lógica de dinero (ventas, pagos, fiado) y lógica fiscal (FEL) donde errores tienen consecuencia legal directa. Se necesita un lenguaje que ofrezca buen rendimiento en I/O (llamadas a certificador FEL, pasarela de pago, sync con Postgres), tipado fuerte, y una superficie de ataque de dependencias manejable, sin sacrificar demasiada velocidad de desarrollo para un equipo pequeño.

Se compararon Node.js/TypeScript, Go y Rust (ver investigación previa de tech stack).

## Decisión

Usar **Go** (framework Gin o Fiber, a definir en implementación) como lenguaje del backend.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| Node.js + TypeScript | Ecosistema y velocidad de desarrollo superiores, pero peor en CPU-bound, y el árbol de dependencias de npm implica mayor superficie de riesgo de supply-chain para un sistema que maneja pagos. |
| Rust (Axum) | Mejor rendimiento y garantías de memoria, pero curva de aprendizaje alta y velocidad de desarrollo baja — no se justifica para el volumen de transacciones de una pyme. |
| Python/Django | Rápido para prototipar, fuerte en reporting, pero rendimiento inferior y menos natural para APIs concurrentes de alto I/O. |

## Consecuencias

**Positivas**
- Binario compilado, tipado estático, dependencias explícitas y mínimas por convención del lenguaje.
- Buen desempeño en I/O concurrente (llamadas a servicios externos: certificador, pasarela, WhatsApp).
- Menor superficie de ataque por dependencias que Node.js.

**Negativas / trade-offs aceptados**
- Ecosistema de librerías más chico que Node para integraciones de terceros — puede requerir escribir más código de integración a mano (ej. clientes HTTP hacia INFILE) en vez de usar un SDK ya hecho.
- Bolsa de talento Go es menor que Node/Python en el mercado local — riesgo a mitigar si el equipo crece.

## Referencias

- Ver comparación de stacks en `IDEA.md`.
