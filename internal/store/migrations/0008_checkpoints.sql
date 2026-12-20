-- A checkpoint closes a module (unit) of a certification track: a round of
-- exercises picked from the unit's lessons, answered once each, that passes
-- at a minimum score and unlocks the next module.
CREATE TABLE checkpoints (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    track        text        NOT NULL,
    unit         text        NOT NULL,
    started_at   timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    correct      integer,
    total        integer,
    passed       boolean,
    xp_awarded   integer
);

CREATE INDEX checkpoints_user_unit_idx ON checkpoints (user_id, track, unit) WHERE completed_at IS NOT NULL;
CREATE INDEX checkpoints_completed_at_idx ON checkpoints (completed_at) WHERE completed_at IS NOT NULL;

CREATE TABLE checkpoint_items (
    checkpoint_id uuid    NOT NULL REFERENCES checkpoints (id) ON DELETE CASCADE,
    position      integer NOT NULL,
    lesson        text    NOT NULL,
    exercise_id   text    NOT NULL,
    PRIMARY KEY (checkpoint_id, position),
    UNIQUE (checkpoint_id, lesson, exercise_id)
);

-- Only the first answer to each exercise counts.
CREATE TABLE checkpoint_answers (
    checkpoint_id uuid        NOT NULL REFERENCES checkpoints (id) ON DELETE CASCADE,
    lesson        text        NOT NULL,
    exercise_id   text        NOT NULL,
    correct       boolean     NOT NULL,
    answered_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (checkpoint_id, lesson, exercise_id)
);
