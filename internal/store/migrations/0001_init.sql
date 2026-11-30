CREATE TABLE users (
    id               text PRIMARY KEY,
    xp               bigint      NOT NULL DEFAULT 0,
    streak           integer     NOT NULL DEFAULT 0,
    longest_streak   integer     NOT NULL DEFAULT 0,
    last_active_date date,
    created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE lesson_attempts (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson       text        NOT NULL,
    started_at   timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    xp_awarded   integer
);

CREATE INDEX lesson_attempts_completed_idx
    ON lesson_attempts (user_id, lesson)
    WHERE completed_at IS NOT NULL;

CREATE TABLE attempt_answers (
    id          bigserial PRIMARY KEY,
    attempt_id  uuid        NOT NULL REFERENCES lesson_attempts (id) ON DELETE CASCADE,
    exercise_id text        NOT NULL,
    correct     boolean     NOT NULL,
    answered_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX attempt_answers_attempt_idx ON attempt_answers (attempt_id, id);
