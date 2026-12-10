-- name: CreateSession :execrows
WITH expired_sessions AS (
    DELETE FROM auth_sessions WHERE expires_at <= CURRENT_TIMESTAMP
),
student_group AS (
    SELECT (array_agg(keycloak_id))[1] AS id
    FROM groups
    WHERE sqlc.arg(sync_groups)::boolean
      AND sqlc.arg(role)::user_role = 'student'
      AND archived_at IS NULL
      AND keycloak_path = ANY(sqlc.arg(group_paths)::text[])
    HAVING count(*) = 1
),
signed_in_user AS (
    INSERT INTO users (keycloak_id, full_name, first_name, last_name, email, role, group_id, last_seen_at)
    VALUES (
        sqlc.arg(user_id)::text::uuid, sqlc.narg(full_name), sqlc.narg(first_name),
        sqlc.narg(last_name), sqlc.narg(email), sqlc.arg(role),
        (SELECT id FROM student_group), CURRENT_TIMESTAMP
    )
    ON CONFLICT (keycloak_id) DO UPDATE SET
        full_name = COALESCE(EXCLUDED.full_name, users.full_name),
        first_name = COALESCE(EXCLUDED.first_name, users.first_name),
        last_name = COALESCE(EXCLUDED.last_name, users.last_name),
        email = COALESCE(EXCLUDED.email, users.email),
        role = EXCLUDED.role,
        group_id = CASE
            WHEN sqlc.arg(sync_groups)::boolean THEN EXCLUDED.group_id
            WHEN EXCLUDED.role = 'student' THEN users.group_id
        END,
        last_seen_at = CURRENT_TIMESTAMP,
        updated_at = CURRENT_TIMESTAMP
    WHERE users.deleted_at IS NULL
    RETURNING keycloak_id
)
INSERT INTO auth_sessions (token_hash, user_id, expires_at)
SELECT sqlc.arg(token_hash), keycloak_id, sqlc.arg(expires_at) FROM signed_in_user;

-- name: FindSessionUser :one
SELECT users.keycloak_id::text AS user_id, users.full_name, users.first_name, users.last_name,
       users.email, users.role, users.group_id
FROM auth_sessions
JOIN users ON users.keycloak_id = auth_sessions.user_id
WHERE auth_sessions.token_hash = sqlc.arg(token_hash)
  AND auth_sessions.expires_at > CURRENT_TIMESTAMP
  AND users.deleted_at IS NULL;

-- name: DeleteSession :exec
DELETE FROM auth_sessions WHERE token_hash = sqlc.arg(token_hash);

-- name: FindVisibleGroups :many
SELECT groups.keycloak_id::text AS id, groups.name, groups.qualification, groups.specialty
FROM groups
JOIN users ON users.keycloak_id = sqlc.arg(user_id)::text::uuid AND users.deleted_at IS NULL
WHERE groups.archived_at IS NULL
  AND (users.role IN ('admin', 'teacher') OR groups.keycloak_id = users.group_id)
ORDER BY groups.name, groups.keycloak_id;

-- name: UpsertGroup :batchexec
INSERT INTO groups (keycloak_id, name, qualification, specialty, keycloak_path)
VALUES (
    sqlc.arg(group_id)::text::uuid, sqlc.arg(name), sqlc.narg(qualification),
    sqlc.narg(specialty), sqlc.arg(keycloak_path)::text
)
ON CONFLICT (keycloak_id) DO UPDATE SET
    name = EXCLUDED.name, qualification = EXCLUDED.qualification,
    specialty = EXCLUDED.specialty, keycloak_path = EXCLUDED.keycloak_path,
    archived_at = NULL, updated_at = CURRENT_TIMESTAMP;

-- name: ArchiveMissingGroups :exec
-- Preserve group records referenced by lessons.
UPDATE groups SET archived_at = CURRENT_TIMESTAMP
WHERE keycloak_path IS NOT NULL AND archived_at IS NULL
  AND keycloak_id <> ALL(sqlc.arg(group_ids)::text[]::uuid[]);
