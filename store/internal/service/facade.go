package service

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	"homework3/store/internal/domain"
)

type SubmitWorkInput struct {
	StudentID        string
	AssignmentID     string
	OriginalFilename string
	Content          []byte
}

var ErrArtifactNotFound = errors.New("артефакт не найден")

type Repository interface {
	Save(ctx context.Context, submission *domain.Submission, artifact *domain.Artifact) error
	FindArtifact(ctx context.Context, id string) (*domain.Artifact, error)
}

type Facade struct{ repo Repository }

func NewFacade(repo Repository) *Facade { return &Facade{repo: repo} }

func (f *Facade) SubmitWork(ctx context.Context, input SubmitWorkInput) (*domain.Submission, error) {
	artifactID := rand.Text()
	submission, err := domain.NewSubmission(rand.Text(), input.StudentID, input.AssignmentID, time.Now().UTC(), artifactID)
	if err != nil {
		return nil, err
	}
	artifact, err := domain.NewArtifact(artifactID, input.OriginalFilename, input.Content)
	if err != nil {
		return nil, err
	}
	if err := f.repo.Save(ctx, submission, artifact); err != nil {
		return nil, err
	}
	return submission, nil
}

func (f *Facade) GetArtifact(ctx context.Context, artifactID string) (*domain.Artifact, error) {
	return f.repo.FindArtifact(ctx, artifactID)
}
