package httpapi

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/1chous/kpo/hw3/internal/application"
	"github.com/1chous/kpo/hw3/internal/domain"
)

type APIError struct {
	Code         string `json:"code"`
	Message      string `json:"message"`
	SubmissionID string `json:"submission_id,omitempty"`
}

type RemoteError struct {
	Service string
	Status  int
	Message string
}

func (e *RemoteError) Error() string { return fmt.Sprintf("%s: %s", e.Service, e.Message) }

func writeJSON(w http.ResponseWriter, status int, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "JSON encoding error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	body := APIError{Code: "internal_error", Message: "Внутренняя ошибка сервиса."}
	switch {
	case errors.Is(err, domain.ErrInvalid):
		status = 400
		body.Code = "invalid_request"
		body.Message = err.Error()
	case errors.Is(err, domain.ErrTooLarge):
		status = 413
		body.Code = "file_too_large"
		body.Message = err.Error()
	case errors.Is(err, domain.ErrNotFound):
		status = 404
		body.Code = "not_found"
		body.Message = err.Error()
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		status = 504
		body.Code = "upstream_timeout"
		body.Message = "Истекло время ожидания сервиса."
	default:
		if remote, ok := errors.AsType[*RemoteError](err); ok {
			status = remote.Status
			body.Code = "upstream_error"
			body.Message = remote.Error()
		}
	}
	if partial, ok := errors.AsType[*application.SubmissionError](err); ok {
		body.SubmissionID = partial.SubmissionID
		body.Message = partial.Error()
	}
	if status >= 500 {
		slog.Error("request failed", "error", err)
	}
	writeJSON(w, status, body)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, value any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := json.UnmarshalRead(r.Body, value, json.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("%w: ожидается один JSON-объект с известными полями", domain.ErrInvalid)
	}
	return nil
}

func readUpload(w http.ResponseWriter, r *http.Request) (string, string, string, []byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, domain.MaxFileSize+64*1024)
	if err := r.ParseMultipartForm(domain.MaxFileSize + 64*1024); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return "", "", "", nil, domain.ErrTooLarge
		}
		return "", "", "", nil, fmt.Errorf("%w: ожидается multipart/form-data", domain.ErrInvalid)
	}
	defer r.MultipartForm.RemoveAll()
	if len(r.MultipartForm.File) != 1 || len(r.MultipartForm.File["file"]) != 1 || len(r.MultipartForm.Value["student_id"]) != 1 || len(r.MultipartForm.Value["assignment_id"]) != 1 || len(r.MultipartForm.Value) != 2 {
		return "", "", "", nil, fmt.Errorf("%w: нужны student_id, assignment_id и один file", domain.ErrInvalid)
	}
	f, header, err := r.FormFile("file")
	if err != nil {
		return "", "", "", nil, domain.ErrInvalid
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, domain.MaxFileSize+1))
	if err != nil {
		return "", "", "", nil, err
	}
	student, assignment := r.FormValue("student_id"), r.FormValue("assignment_id")
	if err := domain.ValidateUpload(student, assignment, header.Filename, len(data)); err != nil {
		return "", "", "", nil, err
	}
	return student, assignment, header.Filename, data, nil
}

func baseMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	return mux
}
