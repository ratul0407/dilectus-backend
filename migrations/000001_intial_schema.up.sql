CREATE TYPE user_role AS ENUM (
    'candidate',
    'recruiter'
);

CREATE TABLE users (
    id UUID PRIMARY KEY,
    name TEXT,
    email TEXT NOT NULL UNIQUE,
    user_role user_role NOT NULL,
    password TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE idempotency_records (
    id UUID PRIMARY KEY,
    key TEXT UNIQUE NOT NULL,
    request TEXT NOT NULL,
    response TEXT NOT NULL,
    status_code INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX idx_idempotency_key ON
idempotency_records(key);
