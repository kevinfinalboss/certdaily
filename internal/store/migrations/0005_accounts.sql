-- Accounts. A user without an email is a guest: progress is kept, but labs
-- and the leaderboard need an account.
ALTER TABLE users
    ADD COLUMN name       text,
    ADD COLUMN email      text,
    ADD COLUMN avatar_url text;

-- Emails are stored lowercased.
CREATE UNIQUE INDEX users_email_key ON users (email);

-- How a user signs in: a provider account (github, google) or an email address (email).
CREATE TABLE identities (
    provider   text        NOT NULL,
    subject    text        NOT NULL,
    user_id    text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (provider, subject)
);

CREATE INDEX identities_user_idx ON identities (user_id);

-- Only the SHA-256 of a session token is stored, so a database leak does not leak sessions.
CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id    text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);

CREATE INDEX sessions_user_idx ON sessions (user_id);
CREATE INDEX sessions_expires_idx ON sessions (expires_at);

-- Single-use sign-in links sent by email, also stored as SHA-256.
CREATE TABLE login_tokens (
    token_hash bytea PRIMARY KEY,
    email      text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    used_at    timestamptz
);

CREATE INDEX login_tokens_email_idx ON login_tokens (email, created_at);
