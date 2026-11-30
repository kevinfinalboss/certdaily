-- One row per exercise a learner has seen in a completed lesson: when to review it next.
CREATE TABLE review_items (
    user_id       text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lesson        text        NOT NULL,
    exercise_id   text        NOT NULL,
    interval_days integer     NOT NULL,
    due_date      date        NOT NULL,
    lapses        integer     NOT NULL DEFAULT 0,
    reviewed_at   timestamptz,
    PRIMARY KEY (user_id, lesson, exercise_id)
);

CREATE INDEX review_items_due_idx ON review_items (user_id, due_date);

-- A daily review round: a few due exercises from different lessons.
CREATE TABLE review_shifts (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    started_at   timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    xp_awarded   integer
);

CREATE INDEX review_shifts_completed_idx ON review_shifts (user_id, completed_at) WHERE completed_at IS NOT NULL;

CREATE TABLE review_shift_items (
    shift_id    uuid    NOT NULL REFERENCES review_shifts (id) ON DELETE CASCADE,
    position    integer NOT NULL,
    lesson      text    NOT NULL,
    exercise_id text    NOT NULL,
    PRIMARY KEY (shift_id, position),
    UNIQUE (shift_id, lesson, exercise_id)
);

CREATE TABLE review_answers (
    id          bigserial PRIMARY KEY,
    shift_id    uuid        NOT NULL REFERENCES review_shifts (id) ON DELETE CASCADE,
    lesson      text        NOT NULL,
    exercise_id text        NOT NULL,
    correct     boolean     NOT NULL,
    answered_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX review_answers_shift_idx ON review_answers (shift_id, id);

-- Lessons completed before review shifts existed are due right away.
-- Yesterday's date avoids a day of delay when the database runs ahead of the learner's time zone.
INSERT INTO review_items (user_id, lesson, exercise_id, interval_days, due_date)
SELECT DISTINCT a.user_id, a.lesson, ans.exercise_id, 1, current_date - 1
FROM lesson_attempts a
JOIN attempt_answers ans ON ans.attempt_id = a.id
WHERE a.completed_at IS NOT NULL
ON CONFLICT DO NOTHING;
