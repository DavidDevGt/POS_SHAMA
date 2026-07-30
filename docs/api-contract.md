# Contrato de API — v1

Fuente única de verdad del contrato REST entre el backend (Go/Gin) y el frontend (Angular). Backend y frontend deben coincidir exactamente con lo aquí descrito; cualquier cambio de contrato se hace primero en este documento.

Todas las rutas cuelgan de `/api/v1` y requieren los headers de contexto (stub de desarrollo, ver `httpapi/middleware.go`):

```
X-Negocio-ID: <uuid>
X-Usuario-ID: <uuid>
Content-Type: application/json
```

Convenciones:
- Todos los montos son **centavos enteros** (`int64`). Nunca decimales/floats.
- Los errores de dominio se traducen a HTTP en `httpapi/handlers.go` (`responderError`): `ErrNoEncontrado`→404, `ErrTransicionInvalida`/`ErrPagoExcedeSaldo`/`ErrStockInsuficiente`/`ErrItemNoPendiente`→409, `ErrSinItems`/`ErrMontoInvalido`→422, binding inválido→400.
- El cuerpo de error siempre es `{"error": "mensaje"}`.

---

## Productos (ya implementado)

- `GET /productos` → `{"productos": Producto[] | null}`
- `POST /productos` `{nombre, precio_venta_cent, costo_cent?, stock?, categoria?}` → `Producto` (201)
- `PUT /productos/:id` `{nombre, precio_venta_cent, costo_cent?, stock?, categoria?}` → `Producto` (200)

`Producto`: `{ID, NegocioID, Nombre, Descripcion, Categoria, PrecioVenta, Costo, Stock, Activo, CreadoEn, ActualizadoEn}`

## Clientes (NUEVO — a implementar)

El cliente es clave para el fiado (saber quién debe) y para el canal WhatsApp (teléfono). `NIT` por defecto `"CF"` (consumidor final) si no se envía.

- `GET /clientes` → `{"clientes": Cliente[] | null}` (orden por nombre)
- `POST /clientes` `{nombre, telefono?, nit?}` → `Cliente` (201)

`Cliente`: `{ID, NegocioID, Nombre, Telefono, NIT, CreadoEn}`

## Cotizaciones (POST/transiciones ya implementados; GET list NUEVO)

- `GET /cotizaciones` → `{"cotizaciones": Cotizacion[] | null}` (más recientes primero) — **NUEVO**
- `POST /cotizaciones` `{cliente_id, dias_vigencia?, items:[{producto_id, cantidad}]}` → `Cotizacion` (201)
- `POST /cotizaciones/:id/enviar` → `Cotizacion` (200)
- `POST /cotizaciones/:id/aceptar` → `Cotizacion` (200)
- `POST /cotizaciones/:id/convertir` `{es_credito?, permitir_pedido?}` → `VentaDetalle` (201)

`Cotizacion`: `{ID, NegocioID, ClienteID, Estado, Items:[CotizacionItem], FechaExpiracion, CreadaPor, CreadaEn, VentaID}`
`CotizacionItem`: `{ID, ProductoID, Descripcion, Cantidad, PrecioUnitario}`
`Estado`: `draft | sent | accepted | expired | converted_to_sale`

## Ventas (POST/GET:id/pagos/entregar/pendientes ya implementados; GET list NUEVO)

- `GET /ventas` → `{"ventas": VentaResumen[] | null}` (más recientes primero) — **NUEVO**
- `POST /ventas` `{cliente_id?, es_credito?, permitir_pedido?, items:[{producto_id, cantidad}]}` → `VentaDetalle` (201)
- `GET /ventas/:id` → `VentaDetalle` (200)
- `POST /ventas/:id/pagos` `{metodo, monto_cent, referencia_pasarela?}` → `VentaDetalle` (200)
- `POST /ventas/:id/items/:itemId/entregar` → `VentaDetalle` (200)
- `GET /entregas-pendientes` → `{"pendientes": ItemPendiente[] | null}`

`VentaDetalle` (envoltura que expone los derivados calculados por el dominio):
```json
{
  "venta": { "ID", "NegocioID", "ClienteID", "CotizacionOrigenID", "Items":[VentaItem], "Pagos":[Pago], "EsCredito", "EstadoCertificacion", "RegimenAlVender", "CreadaPor", "CreadaEn" },
  "total_cent": int64,
  "pagado_cent": int64,
  "saldo_pendiente_cent": int64,
  "saldada": bool,
  "tiene_pendientes": bool
}
```
`VentaItem`: `{ID, ProductoID, Descripcion, Cantidad, PrecioUnitario, EstadoEntrega}` — `EstadoEntrega`: `entregado | pendiente_abastecimiento`
`Pago`: `{ID, VentaID, Metodo, Monto, ReferenciaPasarela, RecibidoPor, RecibidoEn}` — `Metodo`: `efectivo | tarjeta | abono_fiado`
`VentaResumen` (para el listado; forma libre, mínimo): `{ID, ClienteID, EsCredito, EstadoCertificacion, TotalCent, SaldoPendienteCent, TienePendientes, CreadaEn}`
`ItemPendiente`: `{VentaID, ItemID, ProductoID, ClienteID, Descripcion, Cantidad, CreadaEn}`

---

## Notas de diseño que el contrato preserva

- **Venta bajo pedido (ADR-0012):** `permitir_pedido` autoriza vender ítems sin stock; sin él y sin stock → 409. El estado vive por ítem (`EstadoEntrega`).
- **Fiado (ADR-0010):** el saldo es derivado; el frontend nunca lo calcula, lo lee de `saldo_pendiente_cent`.
- **FEL asíncrono (ADR-0011):** el frontend muestra `EstadoCertificacion`; no espera la factura al vender.
- **FEL sin implementar:** la integración real con certificador (INFILE) queda como stub (`fel/infile`) — no se programa ahora, solo el mock sirve para desarrollo.
