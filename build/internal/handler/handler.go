package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"homework3/build/internal/service"
)

type handler struct{ facade *service.Facade }

type analysisRequest struct {
	SubmissionID string `json:"submission_id"`
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
	ArtifactID   string `json:"artifact_id"`
}

type reportResponse struct {
	SubmissionID string `json:"submission_id"`
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
	Passed       bool   `json:"passed"`
	Details      string `json:"details"`
}

func NewHandler(facade *service.Facade) http.Handler {
	h := &handler{facade: facade}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /analyze", h.analyzeWork)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", h.listReports)
	return mux
}

func (h *handler) analyzeWork(w http.ResponseWriter, r *http.Request) {
	var input analysisRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "ожидается JSON с данными сдачи")
		return
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		writeError(w, http.StatusBadRequest, "ожидается один JSON-объект")
		return
	}

	report, err := h.facade.Analyze(r.Context(), service.AnalyzeInput(input))
	switch {
	case errors.Is(err, service.ErrInvalidAnalysis):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrArtifactNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrStoreUnavailable):
		log.Printf("ошибка Build: %v", err)
		writeError(w, http.StatusBadGateway, service.ErrStoreUnavailable.Error())
	case err != nil:
		serverError(w, err)
	default:
		writeJSON(w, http.StatusOK, reportResponse(report))
	}
}

func (h *handler) listReports(w http.ResponseWriter, r *http.Request) {
	assignmentID := strings.TrimSpace(r.PathValue("assignment_id"))
	if assignmentID == "" {
		writeError(w, http.StatusBadRequest, "укажите assignment_id")
		return
	}

	reports, err := h.facade.ListReports(r.Context(), assignmentID)
	if err != nil {
		serverError(w, err)
		return
	}
	response := make([]reportResponse, 0, len(reports))
	for _, report := range reports {
		response = append(response, reportResponse(report))
	}
	writeJSON(w, http.StatusOK, response)
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("ошибка Build: %v", err)
	writeError(w, http.StatusInternalServerError, "внутренняя ошибка Build")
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
