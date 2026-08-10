-- +goose Up
CREATE TABLE
  agents (
    id UUID PRIMARY KEY DEFAULT uuidv7 (),
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now (),
    CONSTRAINT agents_status_check CHECK (status IN ('draft', 'active', 'archived'))
  );

CREATE INDEX agents_created_at_idx ON agents (created_at DESC);

-- +goose Down
DROP TABLE agents;