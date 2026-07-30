# Modelo del dominio (nivel conceptual)

Este documento modela **conceptos del negocio, no tablas**. La regla que lo gobierna: si dos conceptos tienen reglas distintas, son entidades distintas aunque compartan columnas. Una Cotización y una Venta se parecen estructuralmente (cliente, ítems, total) pero obedecen reglas opuestas — una es intención sin efectos, la otra es compromiso que mueve inventario, caja y obligaciones fiscales. Modelarlas juntas "porque se parecen" sería optimizar el esquema a costa del dominio ([ADR-0004](../adr/0004-quote-sale-state-pattern.md)).

El esquema físico (tipos, índices, particiones) se deriva de este modelo al implementar; lo que este documento fija son los conceptos y sus fronteras.

## Entidades principales

```mermaid
erDiagram
    NEGOCIO ||--o{ USUARIO : emplea
    NEGOCIO ||--o{ PRODUCTO : cataloga
    NEGOCIO ||--o{ CLIENTE : atiende
    NEGOCIO ||--o{ COTIZACION : emite
    NEGOCIO ||--o{ VENTA : registra
    NEGOCIO ||--|| CONFIGURACION_FISCAL : tiene

    CLIENTE ||--o{ COTIZACION : recibe
    CLIENTE ||--o{ VENTA : realiza

    COTIZACION ||--|{ COTIZACION_ITEM : contiene
    COTIZACION_ITEM }o--|| PRODUCTO : referencia
    COTIZACION |o--o| VENTA : "se convierte en (0..1)"

    VENTA ||--|{ VENTA_ITEM : contiene
    VENTA_ITEM }o--|| PRODUCTO : referencia
    VENTA ||--o| DTE : genera
    VENTA ||--o{ PAGO : recibe

    DTE }o--|| CONFIGURACION_FISCAL : "usa tipo de documento de"
```

## Entidades

- **Negocio** — el tenant. Contiene la `ConfiguracionFiscal` (régimen, NIT, certificador configurado).
- **Usuario** — empleado con acceso al sistema; un login por persona, requisito de trazabilidad (ver [security.md](security.md)).
- **Producto** — catálogo, con stock y costo.
- **Cliente** — nombre, teléfono (clave para WhatsApp), NIT si aplica.
- **ConfiguracionFiscal** — régimen (`general` | `pequeno_contribuyente`), NIT del negocio, certificador FEL configurado y sus credenciales.
- **Cotización** — documento borrador. Nunca descuenta stock. Tiene vigencia (`fecha_expiracion`).
- **Venta** — documento confirmado. Se cobra y se certifica igual sin importar si el producto ya está en el local; cada `VentaItem` descuenta stock en el momento en que queda `entregado` (ver venta bajo pedido, abajo).
- **DTE** — resultado de la certificación fiscal de una Venta (XML + PDF + número de autorización SAT). Se emite de forma asíncrona: la venta no espera al certificador ([ADR-0011](../adr/0011-async-fel-certification.md)).
- **Pago** — uno o más registros de cobro asociados a una Venta (efectivo, tarjeta tokenizada, abono de fiado).

### Fiado: por qué es una Venta y no otra cosa

El fiado se modela como **Venta con saldo pendiente** (total menos suma de pagos), nunca como cotización ni como estado intermedio. El principio: el inventario nunca miente. Si el producto salió del negocio, hubo una venta — lo que está pendiente es el cobro, no la transacción. Detalle y alternativas descartadas en [ADR-0010](../adr/0010-fiado-as-sale-with-balance.md).

### Venta bajo pedido: por qué es un estado del ítem y no otra entidad

Vender algo que el negocio no tiene todavía (se le consigue al cliente y se le vende igual) **no es una entidad nueva** — es una `Venta` normal donde uno o más `VentaItem` tienen `estado_entrega = pendiente_abastecimiento` en vez de `entregado`. La razón: el negocio confirmó que si el cliente pide factura, se le da sin importar si el producto ya está en el local — la venta bajo pedido es un compromiso fiscal y financiero idéntico a cualquier venta, solo que la entrega física de algunos ítems ocurre después. Por eso vive como un campo del ítem, no como una máquina de estados paralela.

Reglas:
- El stock se descuenta **por ítem**, no por venta: un ítem `entregado` lo descontó al crearse la venta; uno `pendiente_abastecimiento` lo descuenta cuando se completa (`EntregarItem`), cuando la mercadería ya llegó.
- Un ítem solo nace `pendiente_abastecimiento` si el vendedor lo autoriza explícitamente — nunca automático. Sin autorización y sin stock, la operación falla con `ErrStockInsuficiente` (nunca un error genérico).
- Esto permite carritos mixtos: parte de la venta sale ya, parte queda pendiente, en el mismo documento.
- El worker de certificación (ADR-0011) no cambia: nunca dependió del estado del inventario.

Detalle, alternativas descartadas (una entidad `Pedido` separada, stock negativo) y riesgos abiertos (reembolsos, abastecimiento a proveedor fuera de alcance del MVP) en [ADR-0012](../adr/0012-venta-bajo-pedido-estado-entrega-item.md).

## Máquina de estados: Cotización → Venta

```mermaid
stateDiagram-v2
    [*] --> Draft: crear cotización
    Draft --> Sent: compartir (WhatsApp/link)
    Sent --> Accepted: cliente confirma
    Sent --> Expired: vence fecha_expiracion
    Draft --> Expired: vence sin enviar
    Accepted --> ConvertedToSale: conversión (copia ítems)
    ConvertedToSale --> [*]
    Expired --> [*]

    note right of ConvertedToSale
        A partir de aquí la entidad
        Venta es la fuente de verdad.
        La Cotización queda como
        registro histórico, inmutable.
    end note
```

Reglas duras:
- Ninguna transición de `Cotizacion` afecta `stock` ni `caja`. Solo la creación de una `Venta` lo hace.
- La conversión copia los ítems de la cotización a una nueva `Venta` — nunca se muta la cotización para "convertirla" en venta in-place, para preservar el historial exacto de lo cotizado.
- No hay reserva de inventario en el MVP (ver "Próximos pasos" en `IDEA.md` — deliberadamente fuera de alcance inicial).

## Notas de sincronización offline

- Las tablas que participan en el flujo de venta en el punto de venta (`Producto`, `Cliente`, `Venta`, `VentaItem`, `Pago`) deben replicarse a SQLite local vía PowerSync.
- `DTE` (certificación fiscal) **no se genera offline** — requiere conectividad para llamar al certificador. Una `Venta` completada offline queda en estado `pendiente_certificacion` hasta que hay red; el negocio puede seguir vendiendo, pero la factura se emite en cuanto sincroniza ([ADR-0011](../adr/0011-async-fel-certification.md)).
- `ConfiguracionFiscal` es de solo lectura en el cliente — se edita únicamente desde el backend para evitar inconsistencias de régimen fiscal entre dispositivos ([ADR-0009](../adr/0009-fiscal-regime-as-business-config.md)).
