package service

import (
	"context"
	"errors"
	"strings"

	"homework3/build/internal/domain"
)

var (
	ErrInvalidAnalysis  = errors.New("укажите submission_id, student_id, assignment_id и artifact_id")
	ErrArtifactNotFound = errors.New("артефакт не найден")
	ErrStoreUnavailable = errors.New("не удалось получить артефакт из Store")
)

type ArtifactReader interface {
	Size(ctx context.Context, artifactID string) (int64, error)
}

type Repository interface {
	FindByAssignment(ctx context.Context, assignmentID string) ([]domain.BuildReport, error)
	Save(ctx context.Context, report domain.BuildReport) error
}

type AnalyzeInput struct {
	SubmissionID string
	StudentID    string
	AssignmentID string
	ArtifactID   string
}

type Facade struct {
	artifacts ArtifactReader
	repo      Repository
}

func NewFacade(artifacts ArtifactReader, repo Repository) *Facade {
	return &Facade{artifacts: artifacts, repo: repo}
}

func (f *Facade) Analyze(ctx context.Context, input AnalyzeInput) (domain.BuildReport, error) {
	input.SubmissionID = strings.TrimSpace(input.SubmissionID)
	input.StudentID = strings.TrimSpace(input.StudentID)
	input.AssignmentID = strings.TrimSpace(input.AssignmentID)
	input.ArtifactID = strings.TrimSpace(input.ArtifactID)
	if input.SubmissionID == "" || input.StudentID == "" || input.AssignmentID == "" || input.ArtifactID == "" {
		return domain.BuildReport{}, ErrInvalidAnalysis
	}

	size, err := f.artifacts.Size(ctx, input.ArtifactID)
	if err != nil {
		return domain.BuildReport{}, err
	}

	passed := size > 0
	details := "файл пустой"
	if passed {
		details = "файл непустой"
	}
	report := domain.BuildReport{
		SubmissionID: input.SubmissionID,
		StudentID:    input.StudentID,
		AssignmentID: input.AssignmentID,
		Passed:       passed,
		Details:      details,
	}
	if err := f.repo.Save(ctx, report); err != nil {
		return domain.BuildReport{}, err
	}
	return report, nil
}

func (f *Facade) ListReports(ctx context.Context, assignmentID string) ([]domain.BuildReport, error) {
	return f.repo.FindByAssignment(ctx, assignmentID)
}
