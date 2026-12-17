package repository

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"homework3/store/internal/domain"
	"homework3/store/internal/service"
)

//go:embed schema.sql
var storeSchema string

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(ctx context.Context, db *sql.DB) (*SQLiteRepository, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("начать транзакцию создания таблиц: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, storeSchema); err != nil {
		return nil, fmt.Errorf("создать таблицы Store: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("сохранить схему Store: %w", err)
	}
	return &SQLiteRepository{db: db}, nil
}

func (r *SQLiteRepository) Save(ctx context.Context, submission *domain.Submission, artifact *domain.Artifact) error {
	if submission == nil || artifact == nil {
		return errors.New("для сохранения нужны сдача и артефакт")
	}
	if submission.ArtifactID() != artifact.ID() {
		return errors.New("сдача ссылается на другой артефакт")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("начать транзакцию сохранения сдачи: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO artifacts (id, original_filename, content) VALUES (?, ?, ?)`,
		artifact.ID(), artifact.OriginalFilename(), artifact.Content(),
	)
	if err != nil {
		return fmt.Errorf("сохранить артефакт: %w", err)
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO submissions (id, student_id, assignment_id, submitted_at, artifact_id)
		 VALUES (?, ?, ?, ?, ?)`,
		submission.ID(), submission.StudentID(), submission.AssignmentID(),
		submission.SubmittedAt().UTC().Format(time.RFC3339Nano), submission.ArtifactID(),
	)
	if err != nil {
		return fmt.Errorf("сохранить сдачу: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("завершить транзакцию сохранения сдачи: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) FindArtifact(ctx context.Context, id string) (*domain.Artifact, error) {
	var filename string
	var content []byte
	err := r.db.QueryRowContext(ctx,
		`SELECT original_filename, content FROM artifacts WHERE id = ?`, id,
	).Scan(&filename, &content)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrArtifactNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("найти артефакт: %w", err)
	}
	return domain.NewArtifact(id, filename, content)
}
