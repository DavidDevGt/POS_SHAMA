BEGIN;
DROP INDEX IF EXISTS idx_venta_item_pendientes;
ALTER TABLE venta_item DROP COLUMN IF EXISTS estado_entrega;
COMMIT;
