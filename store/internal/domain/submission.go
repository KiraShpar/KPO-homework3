package domain

import (
	"errors"
	"strings"
	"time"
)

type Submission struct {
	id           string
	studentID    string
	assignmentID string
	submittedAt  time.Time
	artifactID   string
}

func NewSubmission(id, studentID, assignmentID string, submittedAt time.Time, artifactID string) (*Submission, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("укажите ID сдачи")
	}
	if strings.TrimSpace(studentID) == "" {
		return nil, errors.New("укажите ID студента")
	}
	if strings.TrimSpace(assignmentID) == "" {
		return nil, errors.New("укажите ID задания")
	}
	if submittedAt.IsZero() {
		return nil, errors.New("укажите время сдачи")
	}
	if strings.TrimSpace(artifactID) == "" {
		return nil, errors.New("укажите ID артефакта")
	}

	return &Submission{
		id:           id,
		studentID:    studentID,
		assignmentID: assignmentID,
		submittedAt:  submittedAt,
		artifactID:   artifactID,
	}, nil
}

func (s Submission) ID() string {
	return s.id
}

func (s Submission) StudentID() string {
	return s.studentID
}

func (s Submission) AssignmentID() string {
	return s.assignmentID
}

func (s Submission) SubmittedAt() time.Time {
	return s.submittedAt
}

func (s Submission) ArtifactID() string {
	return s.artifactID
}
