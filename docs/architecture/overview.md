# Arquitectura — POS SHAMA

Este es el documento maestro de arquitectura. Su objetivo no es listar tecnologías, sino capturar el razonamiento que produjo el sistema: qué problema existe, bajo qué restricciones se diseñó, qué principios guiaron cada decisión y qué se sacrificó a cambio. Las tecnologías aparecen al final, porque son consecuencia de todo lo anterior — nunca el punto de partida.

---

## 1. Visión

Un sistema de punto de venta para negocios pequeños, empezando por Guatemala, que permita **vender rápido, sin internet, y conversar con el cliente por el canal que ya usa** — mientras el cumplimiento fiscal (FEL/SAT) ocurre en segundo plano, sin que el dueño del negocio tenga que entenderlo.

El éxito del sistema no se mide en funcionalidades, sino en tres capacidades:

1. El negocio **nunca deja de cobrar**, ni siquiera sin conexión.
2. El negocio **nunca emite un documento fiscal incorrecto** por error del sistema.
3. El negocio **nunca obliga al cliente a cambiar de canal** — la conversación sigue en WhatsApp.

## 2. Problema

Los negocios pequeños de Guatemala (tiendas, ferreterías, servicios) operan hoy con una combinación de cuaderno, calculadora y WhatsApp. Esa combinación funciona — hasta que deja de funcionar:

- **Las cotizaciones se confunden con ventas.** Un precio ofrecido en WhatsApp no es un compromiso, pero sin distinción formal termina contaminando el conteo de ingresos o el inventario mental del dueño.
- **El fiado no tiene registro confiable.** El crédito informal es la norma en el comercio minorista LATAM, y su control depende de la memoria del dueño.
- **La facturación electrónica es obligatoria y hostil.** Desde 2023, todo NIT activo en Guatemala debe emitir FEL. El dueño de una tienda no sabe (ni debería tener que saber) qué es un DTE, un certificador o la diferencia entre FACT y FPEQ.
- **El internet se cae en el peor momento.** Un sistema que detiene una venta por falta de conexión es peor que el cuaderno al que reemplaza — el cuaderno nunca se desconecta.

Los POS existentes resuelven partes de esto, pero típicamente asumen conexión permanente, tratan la cotización como una venta en pausa, e ignoran WhatsApp y el fiado — es decir, ignoran cómo opera realmente el mercado objetivo.

## 3. Contexto

- **Usuario objetivo:** dueños y empleados de pymes sin formación contable ni técnica. Toda complejidad fiscal debe absorberla el sistema, no el usuario.
- **Autoridad fiscal:** la SAT no recibe documentos directamente de los sistemas — exige que un **certificador autorizado** (INFILE, DIGIFACT, etc.) firme y valide cada DTE. El certificador funciona como un notario: sin su firma, el documento no existe legalmente.
- **Canal de comunicación:** WhatsApp domina el comercio conversacional en LATAM (~72% de la región). El negocio ya conversa ahí con sus clientes; el sistema debe integrarse a ese flujo, no crear uno paralelo.
- **Horizonte:** el diseño contempla expansión a otros países LATAM, cada uno con su propio régimen de facturación electrónica. Esto no se construye ahora, pero ninguna decisión debe hacerlo imposible.

## 4. Restricciones

Las restricciones no son obstáculos al diseño — **son el diseño**. Cada una genera directamente una parte de la arquitectura:

| Restricción | Tipo | Consecuencia arquitectónica |
|---|---|---|
| FEL es obligatorio para todo NIT activo; solo un certificador autorizado puede validar un DTE. | Legal | Existe un módulo de facturación, y delega siempre en un certificador externo ([ADR-0005](../adr/0005-fel-certifier-abstraction.md)). |
| El tipo de documento fiscal (FACT/FCAM/FPEQ) depende del régimen del negocio, no de la venta. | Fiscal | El régimen es configuración del tenant, invisible en el flujo de venta ([ADR-0009](../adr/0009-fiscal-regime-as-business-config.md)). |
| Tocar el PAN (número de tarjeta) mete al sistema en el alcance completo de PCI DSS. | Financiera | El sistema nunca ve datos de tarjeta — tokenización delegada a la pasarela ([ADR-0006](../adr/0006-payment-tokenization-pci-scope.md)). |
| La conectividad en el punto de venta es intermitente e impredecible. | Operativa | Base de datos local como fuente de verdad de la UI; sincronización como capa aparte ([ADR-0003](../adr/0003-offline-first-data-strategy.md)). |
| La certificación FEL requiere internet, pero la venta no puede esperar. | Legal + Operativa | Certificación asíncrona: la venta se completa local y el DTE se emite al sincronizar ([ADR-0011](../adr/0011-async-fel-certification.md)). |
| El usuario no tiene formación contable. | Humana | Cero decisiones fiscales en el flujo de venta; los conceptos de dominio usan el lenguaje del negocio (cotización, fiado), no el de la SAT. |
| Equipo pequeño. | De equipo | Se prefiere comprar/delegar lo que no es diferencial (certificación, pagos, sync) y construir solo el dominio propio. |

## 5. Principios

Estos principios duran más que cualquier framework del stack. Ante una decisión nueva, se resuelve contra los principios, no contra las herramientas del momento:

1. **Offline-first no es negociable en el punto de venta.** Toda operación de cobro debe poder completarse sin conexión; la sincronización es responsabilidad de una capa separada, no del flujo de venta.
2. **Los conceptos del dominio se modelan por sus reglas, no por sus columnas.** Cotización y Venta comparten estructura pero tienen reglas fiscales y de inventario opuestas — son entidades distintas ([ADR-0004](../adr/0004-quote-sale-state-pattern.md)). Lo mismo aplica a Factura vs Pago, y a fiado vs cotización ([ADR-0010](../adr/0010-fiado-as-sale-with-balance.md)).
3. **Nunca acoplar el core a un proveedor externo reemplazable.** Certificador FEL, pasarela de pago y BSP de WhatsApp se integran detrás de interfaces propias. El motor del negocio no debe depender de una marca de combustible.
4. **El sistema nunca almacena datos sensibles de pago.** La mejor forma de proteger un dato es no tenerlo.
5. **La complejidad fiscal la absorbe el sistema, nunca el usuario.** El régimen se configura una vez; la venta nunca pregunta nada fiscal.
6. **El cliente (dispositivo) nunca es la autoridad final.** Todo lo que sincroniza desde un dispositivo se revalida en el backend — un POS comprometido no puede inventar realidad contable.

## 6. Modelo del dominio

El modelo completo vive en [data-model.md](data-model.md). Lo esencial para entender el sistema:

- **Negocio** es el tenant y dueño de la **ConfiguracionFiscal** (régimen, NIT, certificador).
- **Cotización** es una intención: se comparte, vence, y jamás toca inventario ni caja.
- **Venta** es un compromiso: descuenta stock, entra a reportes, y genera un **DTE**.
- **Pago** registra cobros (uno o varios por venta) — lo que hace posible el fiado como venta con saldo pendiente.
- **DTE** es el resultado de la certificación fiscal, un documento con validez legal que el sistema solicita pero nunca firma.

La distinción central del dominio es la frontera Cotización/Venta: cruzar esa frontera es el único evento que afecta inventario y caja. Todo lo demás del sistema respeta esa frontera.

## 7. Flujos principales

**Venta rápida (el flujo que paga todo lo demás).** El empleado escanea/busca productos, cobra (efectivo, tarjeta vía pasarela, o fiado) y entrega. Todo ocurre contra SQLite local: cero latencia de red, cero spinners. Si hay internet, la venta sincroniza y se certifica en segundos; si no, queda `pendiente_certificacion` y el negocio sigue vendiendo.

**Cotización → Venta.** El empleado arma una cotización, la envía por WhatsApp (deep-link con mensaje prellenado). Si el cliente acepta, la conversión copia los ítems a una Venta nueva — sin re-digitar, sin mutar la cotización original, que queda como registro histórico de "qué se ofreció".

**Fiado y abonos.** El cliente se lleva el producto: eso es una Venta (el inventario salió), con pagos parciales registrados a lo largo del tiempo. El saldo pendiente es la diferencia entre total y pagos — nunca un estado ambiguo entre cotización y venta.

**Certificación diferida.** Una venta hecha offline existe legalmente "en tránsito": el documento fiscal se emite automáticamente cuando el dispositivo recupera conexión, sin intervención del usuario. Ver [ADR-0011](../adr/0011-async-fel-certification.md) para los límites de este diferimiento.

**Venta bajo pedido.** El cliente quiere algo que el negocio no tiene en existencia; el vendedor autoriza vender el ítem igual, comprometiéndose a conseguirlo. La venta se cobra y se factura de inmediato como cualquier otra —el negocio confirmó que la factura no espera a la entrega física—; solo ese ítem queda marcado para completarse cuando llegue la mercadería, sin bloquear el resto del carrito ni el DTE. Ver [ADR-0012](../adr/0012-venta-bajo-pedido-estado-entrega-item.md).

## 8. Decisiones arquitectónicas

Cada decisión está documentada como ADR con contexto, alternativas descartadas y trade-offs:

| ADR | Decisión | Principio que la origina |
|---|---|---|
| [0001](../adr/0001-backend-language-go.md) | Go como lenguaje de backend | Lógica de dinero exige tipado fuerte y superficie mínima de dependencias |
| [0002](../adr/0002-frontend-framework-angular.md) | Angular como framework frontend | Dominio regulado favorece estructura impuesta sobre flexibilidad |
| [0003](../adr/0003-offline-first-data-strategy.md) | Postgres + SQLite + PowerSync | Offline-first no negociable (principio 1) |
| [0004](../adr/0004-quote-sale-state-pattern.md) | Cotización y Venta como entidades separadas | Conceptos por sus reglas, no sus columnas (principio 2) |
| [0005](../adr/0005-fel-certifier-abstraction.md) | Interfaz propia sobre el certificador FEL | No acoplar el core a proveedores (principio 3) |
| [0006](../adr/0006-payment-tokenization-pci-scope.md) | Nunca tocar el PAN — tokenización | No tener el dato que no se puede proteger (principio 4) |
| [0007](../adr/0007-whatsapp-integration-strategy.md) | Deep-link `wa.me` antes que Business API | Integrarse al flujo existente con costo cero hasta validar |
| [0008](../adr/0008-ai-assisted-development-standards.md) | Estándares de desarrollo asistido por IA | La IA amplifica la disciplina existente — o su ausencia |
| [0009](../adr/0009-fiscal-regime-as-business-config.md) | Régimen fiscal como configuración del negocio | La complejidad fiscal la absorbe el sistema (principio 5) |
| [0010](../adr/0010-fiado-as-sale-with-balance.md) | Fiado como Venta con saldo pendiente | El inventario nunca miente (principio 2) |
| [0011](../adr/0011-async-fel-certification.md) | Certificación FEL asíncrona | La venta nunca espera a un servicio externo (principios 1 y 3) |
| [0012](../adr/0012-venta-bajo-pedido-estado-entrega-item.md) | Venta bajo pedido como estado de entrega por ítem | La factura se da igual sin importar la entrega física (principio 5); conceptos por sus reglas, no por sus columnas (principio 2) |

## 9. Componentes

### Contexto del sistema (C4 — Nivel 1)

```mermaid
C4Context
    title Contexto del sistema — POS SHAMA

    Person(empleado, "Empleado del negocio", "Registra ventas, cotizaciones e inventario")
    Person(cliente, "Cliente final", "Recibe cotizaciones/recibos, compra por catálogo")

    System(pos, "POS SHAMA", "Registro de ventas, cotizaciones, inventario, facturación")

    System_Ext(certificador, "Certificador FEL", "INFILE / DIGIFACT — certifica DTEs ante la SAT")
    System_Ext(sat, "SAT Guatemala", "Autoridad fiscal — valida documentos tributarios")
    System_Ext(pasarela, "Pasarela de pagos", "Recurrente / NeoNet / BAC Credomatic — tokenización")
    System_Ext(whatsapp, "WhatsApp", "Canal de comunicación con el cliente (wa.me / Business API)")

    Rel(empleado, pos, "Usa")
    Rel(pos, certificador, "Envía DTE para certificar", "HTTPS/API")
    Rel(certificador, sat, "Valida y registra", "API SAT")
    Rel(pos, pasarela, "Cobra (token, nunca PAN)", "HTTPS/API")
    Rel(pos, whatsapp, "Envía cotización/recibo", "deep-link / API")
    Rel(cliente, whatsapp, "Recibe mensaje, responde")
```

### Vista de contenedores (C4 — Nivel 2)

```mermaid
C4Container
    title Contenedores — POS SHAMA

    Person(empleado, "Empleado")

    Container(app, "Aplicación Angular (PWA)", "Angular + TypeScript", "UI de ventas, cotizaciones, inventario. Funciona offline.")
    ContainerDb(sqlite, "SQLite local", "SQLite", "Fuente de verdad local en el dispositivo del POS")
    Container(api, "API Backend", "Go (Gin/Fiber)", "Reglas de negocio, autenticación, orquestación de facturación y pagos")
    ContainerDb(postgres, "PostgreSQL", "PostgreSQL", "Fuente de verdad central en la nube")
    Container(sync, "Motor de sincronización", "PowerSync", "Sync bidireccional Postgres <-> SQLite")
    Container(fel, "Módulo de Facturación", "Go", "Interfaz abstracta hacia certificadores FEL")

    Rel(empleado, app, "Usa")
    Rel(app, sqlite, "Lee/escribe", "SQL local")
    Rel(sqlite, sync, "Sincroniza")
    Rel(sync, postgres, "Sincroniza")
    Rel(app, api, "Llama para operaciones que requieren backend", "HTTPS/JSON")
    Rel(api, postgres, "Lee/escribe", "SQL")
    Rel(api, fel, "Solicita certificación de DTE")
```

### Responsabilidades por componente

Cada componente se define tanto por lo que hace como por lo que **no** hace:

| Componente | Por qué existe | Qué NO hace | Si desapareciera… |
|---|---|---|---|
| **App Angular (PWA)** | El empleado necesita cobrar rápido, con o sin red. | No es autoridad de datos: todo lo que escribe se revalida en el backend. No guarda secretos (FEL, pasarela). | No hay punto de venta — es la cara del sistema. |
| **SQLite local** | La venta no puede depender de la red (principio 1). | No es la fuente de verdad del negocio — es una réplica operativa. | El POS vuelve a depender del internet: el producto pierde su razón de ser. |
| **Motor de sync (PowerSync)** | Reconciliar dispositivo y nube es un problema resuelto; construirlo en casa sería asumir riesgo de consistencia financiera sin necesidad. | No aplica reglas de negocio — solo transporta y reconcilia. | Los dispositivos divergen; multi-dispositivo/multi-sucursal se vuelve inviable. |
| **API Backend (Go)** | Alguien tiene que ser la autoridad final: reglas de negocio, autenticación, validación de lo sincronizado. | No procesa pagos con tarjeta (los delega) ni firma documentos fiscales (los delega). | No hay autoridad — cualquier dispositivo comprometido dictaría la contabilidad. |
| **Módulo de Facturación** | La ley exige certificar cada venta; el negocio no debe pensar en eso. | No conoce a INFILE ni a ningún proveedor concreto — solo la interfaz `CertificadorFEL`. | El sistema queda fuera de la ley fiscal guatemalteca. |
| **PostgreSQL** | El negocio necesita una única verdad contable durable, consultable y multi-dispositivo. | No participa en el flujo de venta en vivo — el POS no la espera. | No hay memoria central: reportes, respaldo y multi-sucursal desaparecen. |

## 10. Riesgos y supuestos abiertos

| Riesgo | Impacto | Mitigación planteada |
|---|---|---|
| La API del certificador FEL (INFILE) puede tener particularidades no documentadas hasta integrar en el ambiente de pruebas de la SAT — incluyendo si hay alguna restricción normativa para facturar un bien vendido bajo pedido (no entregado aún). | Alto — bloquea el módulo más crítico del sistema. | Interfaz abstracta ([ADR-0005](../adr/0005-fel-certifier-abstraction.md)) + spike técnico temprano contra el ambiente de pruebas antes de comprometer fechas. |
| Venta bajo pedido no resuelve reembolsos: si el cliente cancela un ítem pendiente ya pagado (total o fiado), no hay flujo de devolución en ningún punto del sistema. | Medio — laguna general, expuesta primero por este caso. | Fuera de alcance del MVP; registrar como funcionalidad pendiente cuando se priorice. |
| El abastecimiento a proveedor (comprar lo que falta) no está modelado; el stock se ajusta manualmente cuando llega la mercadería. | Bajo-Medio — funciona para el MVP, no escala a control de compras real. | Evaluar `Proveedor`/`OrdenCompra` cuando haya evidencia de que el ajuste manual no basta ([ADR-0012](../adr/0012-venta-bajo-pedido-estado-entrega-item.md)). |
| PowerSync/ElectricSQL son relativamente nuevos como categoría; el comportamiento de resolución de conflictos en escenarios reales (dos dispositivos editando el mismo inventario offline) no está validado. | Medio — puede requerir lógica de reconciliación manual. | Prueba de concepto dedicada (ver Roadmap) antes de construir sobre el supuesto. |
| Una venta offline prolongada retrasa la emisión del DTE; la SAT impone plazos de emisión. | Medio — riesgo de incumplimiento fiscal por desconexión larga. | Alertas de ventas `pendiente_certificacion` con antigüedad; definir el umbral con base en la normativa SAT ([ADR-0011](../adr/0011-async-fel-certification.md)). |
| Equipo con más experiencia en React que Angular (el cambio a Angular fue una decisión reciente). | Medio — curva de aprendizaje. | Mitigado por el hecho de que Angular impone más estructura por defecto, reduciendo decisiones arbitrarias de un equipo aprendiendo el framework. |
| El costo real del certificador FEL a distintos volúmenes de transacción no está confirmado con cotización formal. | Bajo-Medio | Confirmar con INFILE antes de fijar pricing del producto final. |

## 11. Trade-offs asumidos

Ninguna decisión del sistema es gratis. Los costos aceptados conscientemente, consolidados:

- **Offline-first cuesta complejidad.** Un componente más (sync), estados intermedios (`pendiente_certificacion`) y escenarios de conflicto que un CRUD conectado no tiene. Se paga porque la disponibilidad en el punto de venta es el atributo #1 del producto.
- **Delegar (certificación, pagos, sync) cuesta dependencia.** El sistema depende de la disponibilidad y precios de terceros. Se paga porque construir esas piezas en casa costaría más y con más riesgo (PCI, consistencia, cumplimiento).
- **Entidades separadas cuestan código.** Cotización y Venta duplican estructura. Se paga porque la alternativa (un flag) convierte errores de filtro en errores contables.
- **Go y Angular cuestan bolsa de talento.** Ambas elecciones tienen mercado laboral menor que Node/React. Se paga a cambio de tipado, estructura y menor superficie de dependencias en un dominio de dinero.
- **`wa.me` cuesta automatización.** El MVP no puede enviar recordatorios automáticos. Se paga porque el costo y la fricción de la Business API no se justifican antes de validar el producto.

## 12. Roadmap

**Fase actual (diseño → MVP):**

1. Esquema de datos inicial (Producto, Cliente, Cotización, Venta, Usuario, ConfiguracionFiscal).
2. Spike técnico contra el ambiente de pruebas del certificador FEL — valida el riesgo #1 antes de fijar la interfaz.
3. Prueba de concepto PowerSync vs ElectricSQL con conflicto real (dos dispositivos, mismo producto, offline) — valida el riesgo #2.
4. Estructura de proyecto (backend Go + frontend Angular) y prototipo del flujo cotización → venta → WhatsApp.

**Orden de trabajo pendiente:** Auth real, sync offline (PowerSync) y el deep-link de WhatsApp en la UI se implementan *después* de cerrar por completo el modelo de dominio y las reglas de negocio — no en paralelo, para no construir sobre un dominio que todavía puede cambiar de forma.

- **WhatsApp (deep-link `wa.me`):** pendiente conectar en las páginas de cotizaciones/ventas del frontend. Número de negocio de prueba: `42173658`.
- **Auth real:** reemplazar `authStub()` ([middleware.go](../../backend/internal/httpapi/middleware.go)) por JWT; hoy los headers `X-Negocio-ID`/`X-Usuario-ID` son fijos.
- **PowerSync:** no iniciado — el frontend habla HTTP directo al backend, sin SQLite local ni sync.

**Evolución prevista (el diseño debe permitirla, no implementarla):**

- **Multi-sucursal:** el modelo Negocio-como-tenant y el sync multi-dispositivo ya lo contemplan; faltaría inventario por ubicación.
- **Multi-país:** la interfaz de certificador es el punto de extensión — cada país es una implementación nueva, no una reescritura.
- **Automatización WhatsApp:** migración consciente de `wa.me` a Business API cuando exista demanda real de recordatorios ([ADR-0007](../adr/0007-whatsapp-integration-strategy.md)).
- **Agentes de compra:** el catálogo público mantiene datos estructurados por si en el futuro lo consumen agentes, no solo personas ([ADR-0008](../adr/0008-ai-assisted-development-standards.md)).

## 13. Stack tecnológico

El stack es la última sección deliberadamente: cada elección es la consecuencia de un principio o restricción ya explicada, no un punto de partida.

| Capa | Elección | Consecuencia de |
|---|---|---|
| Backend | Go (Gin o Fiber) | Restricción de equipo pequeño + dominio de dinero → tipado, dependencias mínimas ([ADR-0001](../adr/0001-backend-language-go.md)) |
| Frontend | Angular (standalone + Signals) + `@angular/pwa` | Dominio regulado + formularios fiscales complejos → estructura impuesta ([ADR-0002](../adr/0002-frontend-framework-angular.md)) |
| Datos | PostgreSQL (nube) + SQLite (local) + PowerSync | Principio offline-first ([ADR-0003](../adr/0003-offline-first-data-strategy.md)) |
| Facturación | Interfaz `CertificadorFEL` → INFILE | Restricción legal FEL + principio de no acoplamiento ([ADR-0005](../adr/0005-fel-certifier-abstraction.md)) |
| Pagos | Recurrente (tokenizado) | Restricción PCI DSS → nunca tocar el PAN ([ADR-0006](../adr/0006-payment-tokenization-pci-scope.md)) |
| Mensajería | Deep-link `wa.me` | Integrarse al canal existente con costo cero ([ADR-0007](../adr/0007-whatsapp-integration-strategy.md)) |

## 14. Referencias

- [IDEA.md](../../IDEA.md) — visión de producto y contexto de negocio.
- [data-model.md](data-model.md) — modelo del dominio en detalle y máquina de estados.
- [security.md](security.md) — modelo de amenazas y decisiones de seguridad.
- [adr/](../adr/) — registro completo de decisiones de arquitectura.
- [glossary.md](../glossary.md) — vocabulario del dominio (FEL, DTE, regímenes, fiado).
- [arc42](https://arc42.org/) y [modelo C4](https://c4model.com/) — estructuras de referencia para este documento.
