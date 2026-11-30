CREATE TABLE lab_completions (
    session      text PRIMARY KEY,
    user_id      text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lab          text        NOT NULL,
    xp           integer     NOT NULL,
    completed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX lab_completions_user_idx ON lab_completions (user_id, completed_at);
