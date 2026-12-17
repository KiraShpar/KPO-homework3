package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"homework3/gateway/internal/model"
)

type Build struct {
	URL  string
	HTTP *http.Client
}

func (b *Build) Analyze(ctx context.Context, submission model.Submission, studentID, assignmentID string) (model.Report, error) {
	var report model.Report
	body, err := json.Marshal(map[string]string{
		"submission_id": submission.SubmissionID,
		"artifact_id":   submission.ArtifactID,
		"student_id":    studentID,
		"assignment_id": assignmentID,
	})
	if err != nil {
		return report, err
	}
	err = request(ctx, b.HTTP, "Build", http.MethodPost, b.URL+"/analyze", "application/json", bytes.NewReader(body), &report)
	if err == nil && (report.SubmissionID != submission.SubmissionID || report.StudentID != studentID || report.AssignmentID != assignmentID) {
		err = errors.New("Build вернул некорректный отчёт")
	}
	return report, err
}

func (b *Build) ListReports(ctx context.Context, id string) ([]model.Report, error) {
	var reports []model.Report
	address := b.URL + "/assignments/" + url.PathEscape(id) + "/reports"
	err := request(ctx, b.HTTP, "Build", http.MethodGet, address, "", nil, &reports)
	return reports, err
}
