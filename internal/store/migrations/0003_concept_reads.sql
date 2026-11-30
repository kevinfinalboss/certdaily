CREATE TABLE concept_reads (
    user_id text        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    concept text        NOT NULL,
    read_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, concept)
);
