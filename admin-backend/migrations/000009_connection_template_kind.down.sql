-- Migration 000009 (down): elimina connection_templates.kind.
-- La guarda evita perder en silencio el tipo de plantillas que no son postgres.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM connection_templates WHERE kind <> 'postgres') THEN
        RAISE EXCEPTION 'No se puede revertir 000009: existen plantillas con kind distinto de postgres';
    END IF;
END $$;

ALTER TABLE connection_templates
    DROP COLUMN IF EXISTS kind;
