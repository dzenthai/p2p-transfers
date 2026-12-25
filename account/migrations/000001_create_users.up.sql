CREATE EXTENSION IF NOT EXISTS CITEXT;

CREATE TABLE IF NOT EXISTS users
(
    id            BIGSERIAL PRIMARY KEY       NOT NULL,
    email         CITEXT UNIQUE               NOT NULL,
    password_hash BYTEA                       NOT NULL,
    verified      BOOL                        NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMP(0) WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMP(0) WITH TIME ZONE NOT NULL DEFAULT NOW(),
    version       BIGINT                      NOT NULL DEFAULT 1
)