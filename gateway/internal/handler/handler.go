package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"

	"homework3/gateway/api"
	"homework3/gateway/internal/model"
	"homework3/gateway/internal/service"
)

const (
	maxFileSize    = 10 << 20
	maxRequestSize = maxFileSize + (1 << 20)
)

type handler struct{ facade *service.Facade }

func NewHandler(facade *service.Facade) http.Handler {
	h := &handler{facade: facade}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", h.submitWork)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", h.listReports)
	api.Register(mux)
	return mux
}

func (h *handler) submitWork(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestSize)
	if err := r.ParseMultipartForm(maxFileSize); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) || errors.Is(err, multipart.ErrMessageTooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "превышен размер запроса")
			return
		}
		writeError(w, http.StatusBadRequest, "ожидается форма multipart/form-data")
		return
	}

	studentID := strings.TrimSpace(r.PostForm.Get("student_id"))
	assignmentID := strings.TrimSpace(r.PostForm.Get("assignment_id"))
	if studentID == "" || assignmentID == "" {
		writeError(w, http.StatusBadRequest, "укажите student_id и assignment_id")
		return
	}
	if assignmentID == "." || assignmentID == ".." {
		writeError(w, http.StatusBadRequest, "assignment_id не может быть точкой или двумя точками")
		return
	}
	files := r.MultipartForm.File["file"]
	if len(files) != 1 || strings.TrimSpace(files[0].Filename) == "" {
		writeError(w, http.StatusBadRequest, "прикрепите один файл в поле file")
		return
	}
	if files[0].Size > maxFileSize {
		writeError(w, http.StatusRequestEntityTooLarge, "размер файла превышает 10 МиБ")
		return
	}

	file, err := files[0].Open()
	if err != nil {
		writeError(w, http.StatusBadRequest, "не удалось прочитать файл")
		return
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "не удалось прочитать файл")
		return
	}

	result, err := h.facade.SubmitWork(r.Context(), model.Work{
		StudentID: studentID, AssignmentID: assignmentID, Filename: files[0].Filename, Content: content,
	})
	if err != nil {
		gatewayError(w, err, result.Submission)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *handler) listReports(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("assignment_id"))
	if id == "" || id == "." || id == ".." {
		writeError(w, http.StatusBadRequest, "укажите assignment_id")
		return
	}
	reports, err := h.facade.ListReports(r.Context(), id)
	if err != nil {
		gatewayError(w, err, model.Submission{})
		return
	}
	writeJSON(w, http.StatusOK, reports)
}

func gatewayError(w http.ResponseWriter, err error, submission model.Submission) {
	status := http.StatusBadGateway
	if errors.Is(err, context.DeadlineExceeded) {
		status = http.StatusGatewayTimeout
	}
	if submission.SubmissionID != "" {
		writeJSON(w, status, map[string]any{
			"error":         "Работа сохранена, результат проверки не получен. " + err.Error(),
			"submission_id": submission.SubmissionID,
			"artifact_id":   submission.ArtifactID,
		})
		return
	}
	writeError(w, status, err.Error())
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("отправить JSON: %v", err)
	}
}
