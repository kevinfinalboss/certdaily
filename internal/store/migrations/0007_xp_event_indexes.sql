-- Indexes for the XP events (lessons, labs and review shifts) by date.
-- The weekly leaderboard filters every user's events by completed_at, and the
-- profile lists one user's newest events first.
CREATE INDEX lesson_attempts_completed_at_idx
    ON lesson_attempts (completed_at) WHERE completed_at IS NOT NULL;
CREATE INDEX lesson_attempts_user_completed_at_idx
    ON lesson_attempts (user_id, completed_at) WHERE completed_at IS NOT NULL;
CREATE INDEX lab_completions_completed_at_idx ON lab_completions (completed_at);
CREATE INDEX review_shifts_completed_at_idx
    ON review_shifts (completed_at) WHERE completed_at IS NOT NULL;
