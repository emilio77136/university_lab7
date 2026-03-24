CREATE TABLE courses (
    code         TEXT PRIMARY KEY,
    title        TEXT        NOT NULL,
    credits      INTEGER     NOT NULL CHECK (credits > 0),
    enrolled     INTEGER     NOT NULL DEFAULT 0,
    instructors  TEXT[]      NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);