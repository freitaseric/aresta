-- name: ListAgents :many
SELECT
  id,
  NAME,
  slug,
  description,
  status,
  created_at,
  updated_at
FROM
  agents
ORDER BY
  created_at DESC;

-- name: GetAgent :one
SELECT
  id,
  NAME,
  slug,
  description,
  status,
  created_at,
  updated_at
FROM
  agents
WHERE
  id=$1
LIMIT
  1;

-- name: CreateAgent :one
INSERT INTO
  agents (NAME, slug, description)
VALUES
  ($1, $2, $3)
RETURNING
  id,
  NAME,
  slug,
  description,
  status,
  created_at,
  updated_at;