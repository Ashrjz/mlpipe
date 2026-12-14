CREATE TABLE datasets (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text        NOT NULL,
    modality   text        NOT NULL CHECK (modality IN ('image', 'csv', 'text')),
    status     text        NOT NULL DEFAULT 'active' CHECK (status IN ('active')),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Supports keyset pagination: ORDER BY created_at DESC, id DESC
CREATE INDEX datasets_created_at_id_idx ON datasets (created_at DESC, id DESC);
