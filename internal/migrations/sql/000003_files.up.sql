CREATE TABLE files (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    dataset_id    uuid        NOT NULL REFERENCES datasets (id) ON DELETE CASCADE,
    original_name text        NOT NULL,
    content_type  text        NOT NULL DEFAULT 'application/octet-stream',
    status        text        NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending', 'completed', 'duplicate')),
    object_key    text        NOT NULL,
    sha256        text        CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    size_bytes    bigint      CHECK (size_bytes >= 0),
    duplicate_of  uuid        REFERENCES files (id),
    created_at    timestamptz NOT NULL DEFAULT now(),
    completed_at  timestamptz,

    UNIQUE (dataset_id, sha256)
);

CREATE INDEX files_dataset_created_idx ON files (dataset_id, created_at, id);
