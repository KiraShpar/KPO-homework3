CREATE TABLE IF NOT EXISTS build_reports (
	submission_id TEXT PRIMARY KEY NOT NULL,
	student_id TEXT NOT NULL,
	assignment_id TEXT NOT NULL,
	passed INTEGER NOT NULL,
	details TEXT NOT NULL
);
