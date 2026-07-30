# 0009. Derivar el tipo de documento fiscal del régimen del negocio, no de cada transacción

- **Estado**: Aceptada
- **Fecha**: 2026-07-20

## Contexto

Guatemala exige emitir un tipo de DTE distinto según el régimen fiscal del emisor: `FPEQ` para Pequeño Contribuyente, `FACT`/`FCAM` para Régimen General. La pregunta de diseño es **dónde vive esa decisión**: ¿se elige en cada venta, o se deriva de algo configurado una vez?

El usuario objetivo no tiene formación contable. Si el flujo de cobro le pregunta "¿FACT o FPEQ?", le estamos trasladando una decisión que no sabe tomar — y un error aquí no es un bug de UI, es un documento tributario inválido ante la SAT. Además, el régimen es una propiedad del NIT del negocio, no de la transacción: un Pequeño Contribuyente no puede emitir FACT en una venta y FPEQ en la siguiente. Preguntar por transacción sería ofrecer opciones que legalmente no existen.

## Decisión

El régimen fiscal vive en `ConfiguracionFiscal`, una configuración del `Negocio` (tenant) que se define una vez, típicamente al dar de alta el negocio. El tipo de DTE se **deriva** automáticamente: régimen + modalidad de la venta (contado → `FACT`, crédito/fiado → `FCAM`, pequeño contribuyente → `FPEQ`). El flujo de venta nunca muestra ni pregunta nada fiscal.

`ConfiguracionFiscal` es de solo lectura en los dispositivos POS: se edita únicamente desde el backend, para que un cambio de régimen sea una operación administrativa explícita y nunca exista ambigüedad entre dispositivos sobre qué documento emitir.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| Elegir el tipo de documento en cada venta (dropdown en el cobro) | Traslada una decisión fiscal a un usuario sin formación contable; permite combinaciones ilegales (FPEQ desde régimen general); añade fricción al flujo que debe ser el más rápido del sistema. |
| Inferir el régimen desde el certificador FEL en cada emisión | Acopla una regla de dominio (qué documento corresponde) a un proveedor externo reemplazable — viola el principio 3 de `architecture/overview.md`; además añade una dependencia de red a una derivación que es puramente local. |
| Régimen por sucursal/dispositivo en vez de por negocio | El régimen está atado al NIT, y el NIT es del negocio. Modelarlo más abajo inventaría una flexibilidad que la ley no contempla. |

## Consecuencias

**Positivas**
- Es estructuralmente imposible que un empleado emita un tipo de documento que no corresponde al régimen del negocio.
- El flujo de cobro queda libre de decisiones fiscales — coherente con el atributo de calidad "facilidad de uso" y el principio de que la complejidad fiscal la absorbe el sistema.
- El cambio de régimen (ej. el negocio supera el tope de Q465,381/año y pasa a Régimen General) es un evento auditable y centralizado, no un ajuste silencioso por dispositivo.

**Negativas / trade-offs aceptados**
- Un cambio de régimen a mitad de operación requiere manejo cuidadoso: las ventas `pendiente_certificacion` anteriores al cambio deben certificarse con el régimen vigente al momento de la venta, no el actual — regla a implementar y testear explícitamente ([ADR-0011](0011-async-fel-certification.md)).
- No se soporta un negocio con múltiples NITs/regímenes simultáneos bajo un mismo tenant. Si ese caso aparece, se modela como negocios separados — restricción aceptada para el MVP.

## Referencias

- `glossary.md` — Pequeño Contribuyente, Régimen General, FACT/FCAM/FPEQ.
- `architecture/data-model.md` — entidad `ConfiguracionFiscal` y su regla de solo-lectura en el cliente.
- [ADR-0005](0005-fel-certifier-abstraction.md) — la regla de derivación vive en el módulo de Ventas, no en la interfaz del certificador.
