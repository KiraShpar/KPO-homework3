package model

type Work struct {
	StudentID, AssignmentID, Filename string
	Content                           []byte
}

type Submission struct {
	SubmissionID string `json:"submission_id"`
	ArtifactID   string `json:"artifact_id"`
	SubmittedAt  string `json:"submitted_at"`
}

type Report struct {
	SubmissionID string `json:"submission_id"`
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
	Passed       bool   `json:"passed"`
	Details      string `json:"details"`
}

type Result struct {
	Submission
	Report *Report `json:"report,omitempty"`
}
