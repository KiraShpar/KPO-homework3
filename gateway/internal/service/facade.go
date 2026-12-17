package service

import (
	"context"

	"homework3/gateway/internal/model"
)

type Store interface {
	Save(context.Context, model.Work) (model.Submission, error)
}

type Build interface {
	Analyze(context.Context, model.Submission, string, string) (model.Report, error)
	ListReports(context.Context, string) ([]model.Report, error)
}

type Facade struct {
	store Store
	build Build
}

func NewFacade(store Store, build Build) *Facade {
	return &Facade{store: store, build: build}
}

func (f *Facade) SubmitWork(ctx context.Context, work model.Work) (model.Result, error) {
	submission, err := f.store.Save(ctx, work)
	if err != nil {
		return model.Result{}, err
	}
	result := model.Result{Submission: submission}
	report, err := f.build.Analyze(ctx, submission, work.StudentID, work.AssignmentID)
	if err != nil {
		return result, err
	}
	result.Report = &report
	return result, nil
}

func (f *Facade) ListReports(ctx context.Context, id string) ([]model.Report, error) {
	return f.build.ListReports(ctx, id)
}
