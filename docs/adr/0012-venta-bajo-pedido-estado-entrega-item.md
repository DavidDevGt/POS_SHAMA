# 0012. Modelar la venta bajo pedido como estado de entrega por ítem, no como entidad separada

- **Estado**: Aceptada
- **Fecha**: 2026-07-20

## Contexto

Un caso de negocio real y frecuente en ferreterías: el cliente quiere comprar algo que el negocio no tiene en existencia en ese momento. El negocio se compromete a conseguirlo (con un proveedor) y vendérselo igual. Hoy el sistema no lo permite — literalmente falla: `producto` tiene `CHECK (stock >= 0)` y `VentaRepo.Crear()` descuenta stock dentro de la transacción de la venta; si no alcanza, todo se revierte, y el error sale como un 500 genérico porque no es un error de dominio reconocido. Un caso de negocio legítimo se ve como una caída del sistema.

La primera pregunta de diseño era si esto amerita una entidad nueva ("Pedido"), análoga a como Cotización es distinta de Venta ([ADR-0004](0004-quote-sale-state-pattern.md)). Se evaluó con el negocio la pregunta que decide el diseño: **¿la factura se emite en el momento del compromiso, o se puede esperar hasta la entrega física?** La respuesta fue tajante: **si el cliente pide factura, hay que dársela**, sin importar si el producto ya está en el local.

Esa respuesta colapsa la distinción que hubiera justificado una entidad separada. Una Cotización es distinta de una Venta porque es *intención sin compromiso* — no hay dinero, no hay DTE, puede no concretarse. La venta bajo pedido, en cambio, **sí es un compromiso real desde el primer momento**, factura de por medio: fiscal y financieramente se comporta exactamente igual que cualquier otra venta (se cobra, entra a reportes, se certifica vía el mismo worker asíncrono de [ADR-0011](0011-async-fel-certification.md), puede ser fiado con saldo derivado como en [ADR-0010](0010-fiado-as-sale-with-balance.md)). Lo único que cambia es una dimensión mucho más acotada: **cuándo sale físicamente cada ítem**, no si la venta existe o se factura.

## Decisión

La venta bajo pedido **no es una entidad nueva** — es una `Venta` normal en la que uno o más ítems tienen `EstadoEntrega = pendiente_abastecimiento` en vez de `entregado`. La venta se crea, se cobra (completo o fiado) y se certifica exactamente igual sin importar el estado de entrega de sus ítems; el worker de certificación (ADR-0011) no necesita ningún cambio, porque nunca dependió del estado del inventario, solo del tiempo y la conectividad.

El stock se descuenta **por ítem**, en el momento en que ese ítem queda `entregado`:
- Al crear la venta, si `producto.Stock >= cantidad`, el ítem nace `entregado` y el stock se descuenta de inmediato (comportamiento actual, sin cambios).
- Si no alcanza, el ítem solo puede nacer `pendiente_abastecimiento` si el vendedor lo autoriza explícitamente (`permitir_pedido` en la petición) — nunca automático y silencioso. Sin esa autorización, la operación completa falla con `ErrStockInsuficiente`, reemplazando el 500 genérico actual por un error de dominio explícito que la UI puede mostrar y ofrecer resolver.
- Cuando la mercadería llega, una operación separada (`EntregarItem`) descuenta el stock de ese ítem específico y lo marca `entregado`. Si tampoco hay stock en ese momento, falla igual que cualquier descuento de stock insuficiente.

Esto permite de forma natural el caso real de **carritos mixtos**: una venta con 4 productos en existencia (salen ya) y 1 que hay que conseguir (queda pendiente), sin necesitar dos documentos ni dos flujos.

## Alternativas consideradas

| Opción | Por qué no se eligió |
|---|---|
| Entidad `Pedido` separada, con su propia máquina de estados y conversión a `Venta` (análoga a Cotización→Venta) | Habría duplicado toda la maquinaria fiscal y de pago que `Venta` ya tiene (DTE, saldo derivado, fiado) para una diferencia que en realidad es de una sola dimensión (disponibilidad física). El negocio confirmó que la factura se da igual — eso quita la razón de ser de una entidad fiscal paralela. |
| Permitir stock negativo en `producto` | Rompe literalmente la garantía de ADR-0010 ("el inventario nunca miente"): un stock negativo no es una cantidad, es una promesa disfrazada de cantidad, y contaminaría cualquier reporte o cálculo que lea `Stock` directamente. |
| Mantener el comportamiento actual (la venta completa falla si un ítem no tiene stock) | Es exactamente el problema que se está resolviendo — y además el error ni siquiera se comunica bien (sale como 500). |
| Autorizar la venta bajo pedido automáticamente cuando falta stock, sin pedir confirmación | Convierte una decisión de negocio (¿el vendedor quiere comprometerse a conseguir esto?) en un comportamiento silencioso del sistema. El vendedor puede preferir ofrecer un sustituto o simplemente no comprometerse — la autorización explícita (`permitir_pedido`) preserva esa decisión humana. |

## Consecuencias

**Positivas**
- Cero cambios al worker de certificación ni al modelo de pagos/fiado: la venta bajo pedido reutiliza toda la maquinaria fiscal existente sin duplicarla.
- Soporta carritos mixtos (parte en stock, parte bajo pedido) de forma natural, porque el estado vive en el ítem, no en la venta completa.
- El bug de UX existente (stock insuficiente = error 500) se corrige como efecto colateral de resolver el problema de fondo: ahora es `ErrStockInsuficiente`, explícito y accionable.
- El reporte operativo "qué le debo entregar a quién" (`GET /entregas-pendientes`) sale de una consulta simple sobre `venta_item.estado_entrega`, sin tablas nuevas.

**Negativas / trade-offs aceptados**
- El abastecimiento en sí (comprarle al proveedor) sigue sin modelarse — para el MVP, cuando la mercadería llega, el stock se ajusta manualmente vía `PUT /productos/:id` antes de poder entregar el ítem pendiente. Es una decisión consciente de no construir "Proveedor" ni "Orden de Compra" antes de validar que se necesita.
- No se resuelven reembolsos: si un cliente cancela un ítem pendiente después de haberlo pagado (total o parcialmente vía fiado), el sistema no tiene ningún flujo de devolución todavía — es una laguna general del sistema, no específica de esta decisión, que queda registrada como riesgo abierto.
- Queda una pregunta fiscal sin verificar formalmente: si hay algún límite normativo (plazos, tipo de documento) para facturar un bien no entregado aún. El negocio confirmó la práctica esperada, pero no se ha validado contra el texto de la normativa SAT ni contra el comportamiento real del certificador — se trata como extensión del riesgo #1 ya documentado (particularidades de INFILE/SAT que solo se conocen al integrar contra el ambiente de pruebas).
- La decisión de "autorizar pedido" es hoy un booleano por operación (`permitir_pedido` aplica a todos los ítems sin stock de esa venta/conversión), no por ítem individual. Si en la práctica el vendedor necesita decidir ítem por ítem dentro del mismo carrito, esta granularidad se puede ampliar después sin romper el modelo — se deja fuera del MVP porque no hay evidencia todavía de que se necesite.

## Referencias

- `architecture/data-model.md` — campo `estado_entrega` en `VentaItem` y su rol en el modelo.
- `architecture/overview.md` — flujo "venta bajo pedido" y actualización del riesgo #1.
- [ADR-0004](0004-quote-sale-state-pattern.md) — el precedente de "reglas distintas → entidades distintas" que este ADR evalúa y decide que no aplica aquí.
- [ADR-0010](0010-fiado-as-sale-with-balance.md), [ADR-0011](0011-async-fel-certification.md) — la maquinaria de pagos y certificación que la venta bajo pedido reutiliza sin cambios.
