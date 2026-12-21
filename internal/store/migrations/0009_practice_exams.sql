-- A practice exam (simulado) of a certification track: a timed round of
-- questions from every module, graded only when it ends.
CREATE TABLE practice_exams (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    track        text        NOT NULL,
    started_at   timestamptz NOT NULL,
    ends_at      timestamptz NOT NULL,
    completed_at timestamptz,
    score        integer,
    passed       boolean,
    xp_awarded   integer
);

-- One exam at a time per track: starting again resumes the open one.
CREATE UNIQUE INDEX practice_exams_open_idx ON practice_exams (user_id, track) WHERE completed_at IS NULL;
CREATE INDEX practice_exams_user_track_idx ON practice_exams (user_id, track, started_at);
CREATE INDEX practice_exams_completed_at_idx ON practice_exams (completed_at) WHERE completed_at IS NOT NULL;

-- The answer can change until the exam ends. points and max_points are set then.
CREATE TABLE practice_exam_items (
    exam_id     uuid    NOT NULL REFERENCES practice_exams (id) ON DELETE CASCADE,
    position    integer NOT NULL,
    unit        text    NOT NULL,
    lesson      text    NOT NULL,
    exercise_id text    NOT NULL,
    submission  jsonb,
    flagged     boolean NOT NULL DEFAULT false,
    points      integer,
    max_points  integer,
    PRIMARY KEY (exam_id, position),
    UNIQUE (exam_id, lesson, exercise_id)
);
