-- 0001_init — esquema inicial. Refleja el modelo conceptual de
-- docs/architecture/data-model.md; los montos son centavos (BIGINT),
-- nunca NUMERIC con decimales ni floats.

BEGIN;

CREATE TABLE negocio (
    id        UUID PRIMARY KEY,
    nombre    TEXT NOT NULL,
    telefono  TEXT NOT NULL DEFAULT '',
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 1:1 con negocio, tabla aparte: es la superficie fiscal, de solo lectura
-- para los dispositivos (ADR-0009) y candidata a excluirse del sync de
-- escritura en PowerSync.
CREATE TABLE configuracion_fiscal (
    negocio_id   UUID PRIMARY KEY REFERENCES negocio(id),
    nit          TEXT NOT NULL,
    regimen      TEXT NOT NULL CHECK (regimen IN ('general', 'pequeno_contribuyente')),
    certificador TEXT NOT NULL DEFAULT 'infile'
);

CREATE TABLE usuario (
    id         UUID PRIMARY KEY,
    negocio_id UUID NOT NULL REFERENCES negocio(id),
    nombre     TEXT NOT NULL,
    email      TEXT NOT NULL,
    rol        TEXT NOT NULL CHECK (rol IN ('admin', 'vendedor', 'inventario')),
    hash_clave TEXT NOT NULL,
    activo     BOOLEAN NOT NULL DEFAULT true,
    creado_en  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (negocio_id, email)
);

CREATE TABLE producto (
    id                UUID PRIMARY KEY,
    negocio_id        UUID NOT NULL REFERENCES negocio(id),
    nombre            TEXT NOT NULL,
    descripcion       TEXT NOT NULL DEFAULT '',
    categoria         TEXT NOT NULL DEFAULT '',
    precio_venta_cent BIGINT NOT NULL CHECK (precio_venta_cent >= 0),
    costo_cent        BIGINT NOT NULL DEFAULT 0 CHECK (costo_cent >= 0),
    -- El stock no puede ser negativo: si una venta intenta descontar más de
    -- lo que hay, la transacción entera falla (ADR-0010: el inventario nunca miente).
    stock             BIGINT NOT NULL DEFAULT 0 CHECK (stock >= 0),
    activo            BOOLEAN NOT NULL DEFAULT true,
    creado_en         TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_producto_negocio ON producto (negocio_id) WHERE activo;

CREATE TABLE cliente (
    id         UUID PRIMARY KEY,
    negocio_id UUID NOT NULL REFERENCES negocio(id),
    nombre     TEXT NOT NULL,
    telefono   TEXT NOT NULL DEFAULT '', -- clave del canal WhatsApp (ADR-0007)
    nit        TEXT NOT NULL DEFAULT 'CF',
    creado_en  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_cliente_negocio ON cliente (negocio_id);

-- Cotización y Venta son tablas separadas a propósito (ADR-0004):
-- es imposible que una cotización entre a un reporte de ingresos
-- por error de filtro, porque vive en otra tabla.
CREATE TABLE cotizacion (
    id               UUID PRIMARY KEY,
    negocio_id       UUID NOT NULL REFERENCES negocio(id),
    cliente_id       UUID NOT NULL REFERENCES cliente(id),
    estado           TEXT NOT NULL CHECK (estado IN ('draft','sent','accepted','expired','converted_to_sale')),
    fecha_expiracion TIMESTAMPTZ NOT NULL,
    creada_por       UUID NOT NULL REFERENCES usuario(id),
    creada_en        TIMESTAMPTZ NOT NULL DEFAULT now(),
    venta_id         UUID NULL -- FK diferida abajo (venta aún no existe aquí)
);
CREATE INDEX idx_cotizacion_negocio_estado ON cotizacion (negocio_id, estado);

CREATE TABLE cotizacion_item (
    id                   UUID PRIMARY KEY,
    cotizacion_id        UUID NOT NULL REFERENCES cotizacion(id),
    producto_id          UUID NOT NULL REFERENCES producto(id),
    descripcion          TEXT NOT NULL, -- congelada al cotizar
    cantidad             BIGINT NOT NULL CHECK (cantidad > 0),
    precio_unitario_cent BIGINT NOT NULL CHECK (precio_unitario_cent >= 0)
);
CREATE INDEX idx_cotizacion_item_cotizacion ON cotizacion_item (cotizacion_id);

CREATE TABLE venta (
    id                   UUID PRIMARY KEY,
    negocio_id           UUID NOT NULL REFERENCES negocio(id),
    cliente_id           UUID NULL REFERENCES cliente(id), -- NULL = consumidor final
    cotizacion_origen_id UUID NULL REFERENCES cotizacion(id),
    es_credito           BOOLEAN NOT NULL DEFAULT false,
    estado_certificacion TEXT NOT NULL DEFAULT 'pendiente_certificacion'
        CHECK (estado_certificacion IN ('pendiente_certificacion','certificada','error_certificacion')),
    error_certificacion  TEXT NULL,
    -- Régimen congelado al vender: una venta pendiente se certifica con el
    -- régimen vigente en su momento, no el actual (ADR-0009/ADR-0011).
    regimen_al_vender    TEXT NOT NULL CHECK (regimen_al_vender IN ('general','pequeno_contribuyente')),
    creada_por           UUID NOT NULL REFERENCES usuario(id),
    creada_en            TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- El worker de certificación (ADR-0011) consulta por este índice parcial.
CREATE INDEX idx_venta_pendientes ON venta (creada_en)
    WHERE estado_certificacion = 'pendiente_certificacion';
CREATE INDEX idx_venta_negocio_fecha ON venta (negocio_id, creada_en);

ALTER TABLE cotizacion
    ADD CONSTRAINT fk_cotizacion_venta FOREIGN KEY (venta_id) REFERENCES venta(id);

CREATE TABLE venta_item (
    id                   UUID PRIMARY KEY,
    venta_id             UUID NOT NULL REFERENCES venta(id),
    producto_id          UUID NOT NULL REFERENCES producto(id),
    descripcion          TEXT NOT NULL,
    cantidad             BIGINT NOT NULL CHECK (cantidad > 0),
    precio_unitario_cent BIGINT NOT NULL CHECK (precio_unitario_cent >= 0)
);
CREATE INDEX idx_venta_item_venta ON venta_item (venta_id);

-- El saldo de una venta NUNCA se almacena: se deriva de sus pagos (ADR-0010).
CREATE TABLE pago (
    id                  UUID PRIMARY KEY,
    venta_id            UUID NOT NULL REFERENCES venta(id),
    metodo              TEXT NOT NULL CHECK (metodo IN ('efectivo','tarjeta','abono_fiado')),
    monto_cent          BIGINT NOT NULL CHECK (monto_cent > 0),
    -- Token/referencia de la pasarela. Por diseño no existe columna alguna
    -- para datos de tarjeta (ADR-0006).
    referencia_pasarela TEXT NOT NULL DEFAULT '',
    recibido_por        UUID NOT NULL REFERENCES usuario(id),
    recibido_en         TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_pago_venta ON pago (venta_id);

CREATE TABLE dte (
    id                  UUID PRIMARY KEY,
    venta_id            UUID NOT NULL UNIQUE REFERENCES venta(id),
    tipo                TEXT NOT NULL CHECK (tipo IN ('FACT','FCAM','FPEQ')),
    numero_autorizacion TEXT NOT NULL,
    serie               TEXT NOT NULL,
    numero              TEXT NOT NULL,
    xml                 BYTEA NOT NULL,
    pdf_url             TEXT NOT NULL DEFAULT '',
    certificado_en      TIMESTAMPTZ NOT NULL
);

COMMIT;
