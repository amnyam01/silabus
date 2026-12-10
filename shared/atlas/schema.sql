CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TYPE user_role AS ENUM ('student', 'teacher', 'admin');
CREATE TYPE lesson_status AS ENUM ('draft', 'published');
CREATE TYPE block_type AS ENUM ('text', 'link', 'file');

CREATE TABLE groups (
    keycloak_id    uuid PRIMARY KEY,
    name           text NOT NULL,
    qualification  text,
    keycloak_path  text,
    archived_at    timestamptz,
    specialty      text,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    keycloak_id    uuid PRIMARY KEY,
    full_name      text,
    first_name     text,
    last_name      text,
    email          text,
    role           user_role NOT NULL,
    group_id       uuid REFERENCES groups (keycloak_id) ON DELETE SET NULL,
    last_seen_at   timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    deleted_at     timestamptz,
    CONSTRAINT users_staff_no_group CHECK (role = 'student' OR group_id IS NULL)
);

CREATE INDEX users_group_id_idx ON users (group_id) WHERE deleted_at IS NULL;
CREATE INDEX users_role_idx ON users (role) WHERE deleted_at IS NULL;

CREATE TABLE auth_sessions (
    token_hash     bytea PRIMARY KEY,
    user_id        uuid NOT NULL REFERENCES users (keycloak_id) ON DELETE CASCADE,
    expires_at     timestamptz NOT NULL
);

CREATE INDEX auth_sessions_user_id_idx ON auth_sessions (user_id);
CREATE INDEX auth_sessions_expires_at_idx ON auth_sessions (expires_at);

CREATE TABLE file_objects (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    bucket         text NOT NULL,
    object_key     text NOT NULL,
    original_name  text NOT NULL,
    mime_type      text NOT NULL,
    size_bytes     bigint NOT NULL CHECK (size_bytes >= 0),
    uploaded_by    uuid NOT NULL REFERENCES users (keycloak_id),
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (bucket, object_key)
);

CREATE INDEX file_objects_uploaded_by_idx ON file_objects (uploaded_by);

CREATE TABLE lessons (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id       uuid NOT NULL REFERENCES groups (keycloak_id) ON DELETE CASCADE,
    teacher_id     uuid NOT NULL REFERENCES users (keycloak_id),
    title          text NOT NULL CHECK (length(btrim(title)) > 0),
    description    text,
    position       integer NOT NULL DEFAULT 0,
    status         lesson_status NOT NULL DEFAULT 'draft',
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    deleted_at     timestamptz
);

CREATE INDEX lessons_group_idx ON lessons (group_id, position) WHERE deleted_at IS NULL;
CREATE INDEX lessons_teacher_idx ON lessons (teacher_id) WHERE deleted_at IS NULL;

CREATE TABLE lesson_blocks (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lesson_id      uuid NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    type           block_type NOT NULL,
    position       integer NOT NULL DEFAULT 0,
    title          text,
    content        text,
    url            text,
    file_id        uuid REFERENCES file_objects (id) ON DELETE RESTRICT,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT lesson_blocks_type_fields CHECK (
        (type = 'text' AND content IS NOT NULL AND url IS NULL AND file_id IS NULL) OR
        (type = 'link' AND url IS NOT NULL AND content IS NULL AND file_id IS NULL) OR
        (type = 'file' AND file_id IS NOT NULL AND content IS NULL AND url IS NULL)
    )
);

CREATE INDEX lesson_blocks_lesson_idx ON lesson_blocks (lesson_id, position);
CREATE INDEX lesson_blocks_file_idx ON lesson_blocks (file_id) WHERE file_id IS NOT NULL;
