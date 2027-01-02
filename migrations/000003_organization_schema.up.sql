CREATE TYPE member_role AS ENUM (
    'admin',
    'organizer',
    'member',
    'participant'
);

CREATE TABLE organizations (
    id UUID PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    bio TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE organization_members (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    organization_id UUID NOT NULL,
    member_role member_role,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_organization_members_users
    FOREIGN KEY (user_id)
    REFERENCES users (id)
);
