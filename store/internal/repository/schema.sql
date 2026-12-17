CREATE TABLE IF NOT EXISTS artifacts (
    id                TEXT PRIMARY KEY NOT NULL CHECK (id <> ''),
    original_filename TEXT NOT NULL CHECK (original_filename <> ''),
    content           BLOB NOT NULL
);

CREATE TABLE IF NOT EXISTS submissions (
    id            TEXT PRIMARY KEY NOT NULL CHECK (id <> ''),
    student_id    TEXT NOT NULL CHECK (student_id <> ''),
    assignment_id TEXT NOT NULL CHECK (assignment_id <> ''),
    submitted_at  TEXT NOT NULL,
    artifact_id   TEXT NOT NULL REFERENCES artifacts(id)
);
