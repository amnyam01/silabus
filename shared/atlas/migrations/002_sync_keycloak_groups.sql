ALTER TABLE groups
    ADD COLUMN keycloak_path text,
    ADD COLUMN archived_at timestamptz;
