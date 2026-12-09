CREATE TABLE auth_sessions (
    token_hash     bytea PRIMARY KEY,
    user_id        uuid NOT NULL REFERENCES users (keycloak_id) ON DELETE CASCADE,
    expires_at     timestamptz NOT NULL
);

CREATE INDEX auth_sessions_user_id_idx ON auth_sessions (user_id);
CREATE INDEX auth_sessions_expires_at_idx ON auth_sessions (expires_at);
