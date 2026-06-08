-- 001_init.up.sql — core schema for the pulsar messaging platform

BEGIN;

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ── Types ─────────────────────────────────────────────────────────────────────

CREATE TYPE workspace_plan AS ENUM ('free', 'pro', 'enterprise');
CREATE TYPE workspace_role AS ENUM ('owner', 'admin', 'member');
CREATE TYPE channel_type   AS ENUM ('public', 'private', 'dm');
CREATE TYPE notification_pref AS ENUM ('all', 'mentions', 'none');

-- ── Users ─────────────────────────────────────────────────────────────────────

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL UNIQUE,
    username      TEXT NOT NULL UNIQUE,
    display_name  TEXT NOT NULL DEFAULT '',
    avatar_url    TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at  TIMESTAMPTZ
);

CREATE INDEX users_email_idx    ON users (email);
CREATE INDEX users_username_idx ON users (username);

-- ── Workspaces ────────────────────────────────────────────────────────────────

CREATE TABLE workspaces (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT           NOT NULL,
    slug       TEXT           NOT NULL UNIQUE,
    owner_id   UUID           NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    plan       workspace_plan NOT NULL DEFAULT 'free',
    created_at TIMESTAMPTZ    NOT NULL DEFAULT now()
);

CREATE INDEX workspaces_owner_idx ON workspaces (owner_id);

-- ── Workspace members ─────────────────────────────────────────────────────────

CREATE TABLE workspace_members (
    workspace_id UUID           NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id      UUID           NOT NULL REFERENCES users(id)      ON DELETE CASCADE,
    role         workspace_role NOT NULL DEFAULT 'member',
    joined_at    TIMESTAMPTZ    NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, user_id)
);

-- ── Channels ──────────────────────────────────────────────────────────────────

CREATE TABLE channels (
    id               UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id     UUID         NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name             TEXT         NOT NULL,
    slug             TEXT         NOT NULL,
    type             channel_type NOT NULL DEFAULT 'public',
    topic            TEXT         NOT NULL DEFAULT '',
    description      TEXT         NOT NULL DEFAULT '',
    created_by       UUID         NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    last_message_id  UUID,
    last_activity_at TIMESTAMPTZ,
    is_archived      BOOLEAN      NOT NULL DEFAULT false,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, slug)
);

CREATE INDEX channels_workspace_idx     ON channels (workspace_id);
CREATE INDEX channels_last_activity_idx ON channels (workspace_id, last_activity_at DESC NULLS LAST);

-- ── Channel members ───────────────────────────────────────────────────────────

CREATE TABLE channel_members (
    channel_id            UUID              NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
    user_id               UUID              NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    last_read_message_id  UUID,
    notification_pref     notification_pref NOT NULL DEFAULT 'all',
    joined_at             TIMESTAMPTZ       NOT NULL DEFAULT now(),
    PRIMARY KEY (channel_id, user_id)
);

-- ── Messages ──────────────────────────────────────────────────────────────────

CREATE TABLE messages (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id       UUID        NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
    user_id          UUID        NOT NULL REFERENCES users(id)    ON DELETE RESTRICT,
    content          TEXT        NOT NULL DEFAULT '',
    thread_parent_id UUID        REFERENCES messages(id) ON DELETE CASCADE,
    is_edited        BOOLEAN     NOT NULL DEFAULT false,
    edited_at        TIMESTAMPTZ,
    is_deleted       BOOLEAN     NOT NULL DEFAULT false,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX messages_channel_created_idx ON messages (channel_id, created_at DESC);
CREATE INDEX messages_thread_idx
    ON messages (thread_parent_id)
    WHERE thread_parent_id IS NOT NULL;
CREATE INDEX messages_user_idx ON messages (user_id);

-- ── Attachments ───────────────────────────────────────────────────────────────

CREATE TABLE attachments (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id   UUID        NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    filename     TEXT        NOT NULL,
    content_type TEXT        NOT NULL,
    size_bytes   BIGINT      NOT NULL,
    storage_key  TEXT        NOT NULL,
    url          TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX attachments_message_idx ON attachments (message_id);

-- ── Reactions ─────────────────────────────────────────────────────────────────

CREATE TABLE reactions (
    message_id UUID        NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    user_id    UUID        NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    emoji      VARCHAR(16) NOT NULL,
    PRIMARY KEY (message_id, user_id, emoji)
);

-- forward reference: channels.last_message_id → messages
ALTER TABLE channels
    ADD CONSTRAINT channels_last_message_fk
    FOREIGN KEY (last_message_id)
    REFERENCES messages(id)
    ON DELETE SET NULL
    DEFERRABLE INITIALLY DEFERRED;

COMMIT;
