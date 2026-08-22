-- +goose Up
CREATE TABLE
  agents (
    id UUID PRIMARY KEY DEFAULT uuidv7 (),
    NAME TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT agents_status_check CHECK (status IN ('draft', 'active', 'archived'))
  );

CREATE INDEX agents_created_at_idx ON agents (created_at DESC);

-- +goose Down
DROP TABLE agents;