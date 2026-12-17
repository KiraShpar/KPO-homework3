package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"homework3/store/internal/service"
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
	mux.HandleFunc("GET /artifacts/{id}", h.getArtifact)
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
		serverError(w, err)
		return
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		serverError(w, err)
		return
	}
	submission, err := h.facade.SubmitWork(r.Context(), service.SubmitWorkInput{
		StudentID:        studentID,
		AssignmentID:     assignmentID,
		OriginalFilename: files[0].Filename,
		Content:          content,
	})
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"submission_id": submission.ID(),
		"artifact_id":   submission.ArtifactID(),
		"submitted_at":  submission.SubmittedAt(),
	})
}

func (h *handler) getArtifact(w http.ResponseWriter, r *http.Request) {
	artifact, err := h.facade.GetArtifact(r.Context(), r.PathValue("id"))
	if errors.Is(err, service.ErrArtifactNotFound) {
		writeError(w, http.StatusNotFound, "артефакт не найден")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	disposition := mime.FormatMediaType("attachment", map[string]string{
		"filename": artifact.OriginalFilename(),
	})
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(artifact.SizeBytes(), 10))
	if _, err := w.Write(artifact.Content()); err != nil {
		log.Printf("отправить файл: %v", err)
	}
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("ошибка Store: %v", err)
	writeError(w, http.StatusInternalServerError, "внутренняя ошибка хранилища")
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
