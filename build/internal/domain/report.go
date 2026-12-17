package domain

type BuildReport struct {
	SubmissionID string
	StudentID    string
	AssignmentID string
	Passed       bool
	Details      string
}
