package repository

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	_ "github.com/mattn/go-sqlite3"

	"homework3/build/internal/domain"
)

//go:embed schema.sql
var buildSchema string

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(ctx context.Context, db *sql.DB) (*SQLiteRepository, error) {
	_, err := db.ExecContext(ctx, buildSchema)
	if err != nil {
		return nil, fmt.Errorf("создать таблицу отчётов: %w", err)
	}
	return &SQLiteRepository{db: db}, nil
}

func (r *SQLiteRepository) Save(ctx context.Context, report domain.BuildReport) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO build_reports (submission_id, student_id, assignment_id, passed, details)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (submission_id) DO UPDATE SET
			student_id = excluded.student_id,
			assignment_id = excluded.assignment_id,
			passed = excluded.passed,
			details = excluded.details
	`, report.SubmissionID, report.StudentID, report.AssignmentID, report.Passed, report.Details)
	if err != nil {
		return fmt.Errorf("сохранить отчёт: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) FindByAssignment(ctx context.Context, assignmentID string) ([]domain.BuildReport, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT submission_id, student_id, assignment_id, passed, details
		FROM build_reports
		WHERE assignment_id = ?
		ORDER BY submission_id
	`, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("запросить отчёты: %w", err)
	}
	defer rows.Close()

	reports := make([]domain.BuildReport, 0)
	for rows.Next() {
		var report domain.BuildReport
		if err := rows.Scan(&report.SubmissionID, &report.StudentID, &report.AssignmentID, &report.Passed, &report.Details); err != nil {
			return nil, fmt.Errorf("прочитать отчёт: %w", err)
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("прочитать отчёты: %w", err)
	}
	return reports, nil
}
