-- Estado propio del Centro de Control. No duplica datos de orq ni de Observer:
-- guarda tareas y eventos del panel.

CREATE TABLE IF NOT EXISTS tareas (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    titulo text NOT NULL,
    estado text NOT NULL DEFAULT 'pendiente',
    creada_en timestamptz NOT NULL DEFAULT now(),
    actualizada_en timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS eventos (
    id bigserial PRIMARY KEY,
    tarea_id uuid REFERENCES tareas (id) ON DELETE CASCADE,
    tipo text NOT NULL,
    datos jsonb NOT NULL DEFAULT '{}'::jsonb,
    creado_en timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS eventos_tarea_idx ON eventos (tarea_id, creado_en);
