CREATE TYPE member_role AS ENUM (
    'admin'
    'organizer'
    'member'
    'participant'
)
CREATE TABLE organizations (
    id UUID PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    bio TEXT NOT NULL,
    profile_picture TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
)

CREATE TABLE organization_members (
    id UUID PRIMARY KEY,
    userId UUID NOT NULL,
    member_role member_role
)
