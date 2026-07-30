-- 0002_venta_bajo_pedido — ADR-0012: venta bajo pedido como estado de
-- entrega por ítem, no como entidad separada. La venta y su DTE se
-- comportan exactamente igual sin importar el stock; lo único nuevo es
-- CUÁNDO sale cada ítem.

BEGIN;

ALTER TABLE venta_item
    ADD COLUMN estado_entrega TEXT NOT NULL DEFAULT 'entregado'
        CHECK (estado_entrega IN ('entregado', 'pendiente_abastecimiento'));

-- Consulta operativa frecuente: "qué le debo entregar a quién todavía".
CREATE INDEX idx_venta_item_pendientes ON venta_item (venta_id)
    WHERE estado_entrega = 'pendiente_abastecimiento';

COMMIT;
