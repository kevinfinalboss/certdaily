-- The language of the site the user last opened, for the emails we send them.
ALTER TABLE users ADD COLUMN locale text NOT NULL DEFAULT 'en';

-- Which optional emails a user gets. No row means every email is on.
-- token is a random secret for the unsubscribe links in those emails.
CREATE TABLE email_preferences (
    user_id     text PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    streak_risk boolean     NOT NULL DEFAULT true,
    streak_lost boolean     NOT NULL DEFAULT true,
    weekly      boolean     NOT NULL DEFAULT true,
    review_due  boolean     NOT NULL DEFAULT true,
    token       text        NOT NULL UNIQUE,
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- Emails waiting to be sent by the notifier, already rendered.
-- dedupe_key makes enqueueing idempotent: a job that runs twice sends once.
CREATE TABLE email_outbox (
    id              bigserial PRIMARY KEY,
    user_id         text REFERENCES users (id) ON DELETE CASCADE,
    kind            text        NOT NULL,
    dedupe_key      text        NOT NULL UNIQUE,
    to_email        text        NOT NULL,
    subject         text        NOT NULL,
    text_body       text        NOT NULL,
    html_body       text        NOT NULL,
    unsubscribe_url text,
    status          text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sending', 'sent', 'failed')),
    attempts        integer     NOT NULL DEFAULT 0,
    last_error      text,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    sent_at         timestamptz
);

CREATE INDEX email_outbox_ready_idx ON email_outbox (next_attempt_at) WHERE status IN ('pending', 'sending');
CREATE INDEX email_outbox_user_idx ON email_outbox (user_id, created_at);
