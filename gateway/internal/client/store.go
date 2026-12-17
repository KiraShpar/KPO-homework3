package client

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"

	"homework3/gateway/internal/model"
)

type Store struct {
	URL  string
	HTTP *http.Client
}

func (s *Store) Save(ctx context.Context, work model.Work) (model.Submission, error) {
	var submission model.Submission
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("student_id", work.StudentID); err != nil {
		return submission, err
	}
	if err := form.WriteField("assignment_id", work.AssignmentID); err != nil {
		return submission, err
	}
	file, err := form.CreateFormFile("file", work.Filename)
	if err != nil {
		return submission, err
	}
	if _, err = file.Write(work.Content); err != nil {
		return submission, err
	}
	if err = form.Close(); err != nil {
		return submission, err
	}
	err = request(ctx, s.HTTP, "Store", http.MethodPost, s.URL+"/submissions", form.FormDataContentType(), &body, &submission)
	if err == nil && (submission.SubmissionID == "" || submission.ArtifactID == "") {
		err = errors.New("Store не вернул идентификаторы сдачи и файла")
	}
	return submission, err
}
