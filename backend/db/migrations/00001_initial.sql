-- Initial schema: access (configuracion, sesion) and fleet (chofer, camion).
-- Every table has a UUID id plus creado_en / actualizado_en stored as timestamptz (UTC, ADR-12).

-- +goose Up

-- +goose StatementBegin
CREATE FUNCTION set_actualizado_en() RETURNS trigger AS $$
BEGIN
    NEW.actualizado_en = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Single-row app settings: the shared password, where to send WhatsApp alerts and when.
CREATE TABLE configuracion (
    id               uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    password_hash    text        NOT NULL,
    whatsapp_destino text,
    hora_avisos      time        NOT NULL DEFAULT '08:00',
    creado_en        timestamptz NOT NULL DEFAULT now(),
    actualizado_en   timestamptz NOT NULL DEFAULT now()
);
-- Only one row may ever exist.
CREATE UNIQUE INDEX configuracion_una_fila ON configuracion ((true));

-- Login sessions; only a hash of the cookie token is stored.
CREATE TABLE sesion (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash     text        NOT NULL UNIQUE,
    expira_en      timestamptz NOT NULL,
    creado_en      timestamptz NOT NULL DEFAULT now(),
    actualizado_en timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE chofer (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre         text        NOT NULL,
    telefono       text,
    activo         boolean     NOT NULL DEFAULT true,
    creado_en      timestamptz NOT NULL DEFAULT now(),
    actualizado_en timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE camion (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    patente             text        NOT NULL,
    marca               text,
    modelo              text,
    anio                smallint,
    tiene_odometro      boolean     NOT NULL DEFAULT true,
    -- Used to estimate km when the truck has no working odometer.
    km_promedio_mensual integer     CHECK (km_promedio_mensual >= 0),
    sale_de_provincia   boolean     NOT NULL DEFAULT false,
    es_reemplazo        boolean     NOT NULL DEFAULT false,
    requiere_atencion   boolean     NOT NULL DEFAULT false,
    -- Status set by hand; "con problema" is computed from open novedades, not stored.
    estado              text        NOT NULL DEFAULT 'operativo'
        CHECK (estado IN ('operativo', 'taller_propio', 'taller_externo', 'esperando_repuesto')),
    -- Vehicle ID card number; it never expires.
    tarjeta_verde       text,
    activo              boolean     NOT NULL DEFAULT true,
    chofer_habitual_id  uuid        REFERENCES chofer (id) ON DELETE SET NULL,
    creado_en           timestamptz NOT NULL DEFAULT now(),
    actualizado_en      timestamptz NOT NULL DEFAULT now()
);
-- Plates are unique regardless of letter case.
CREATE UNIQUE INDEX camion_patente_unica ON camion (upper(patente));
CREATE INDEX camion_chofer_habitual ON camion (chofer_habitual_id);

CREATE TRIGGER configuracion_actualizado_en BEFORE UPDATE ON configuracion
    FOR EACH ROW EXECUTE FUNCTION set_actualizado_en();
CREATE TRIGGER sesion_actualizado_en BEFORE UPDATE ON sesion
    FOR EACH ROW EXECUTE FUNCTION set_actualizado_en();
CREATE TRIGGER chofer_actualizado_en BEFORE UPDATE ON chofer
    FOR EACH ROW EXECUTE FUNCTION set_actualizado_en();
CREATE TRIGGER camion_actualizado_en BEFORE UPDATE ON camion
    FOR EACH ROW EXECUTE FUNCTION set_actualizado_en();

-- +goose Down
DROP TABLE camion;
DROP TABLE chofer;
DROP TABLE sesion;
DROP TABLE configuracion;
DROP FUNCTION set_actualizado_en();
