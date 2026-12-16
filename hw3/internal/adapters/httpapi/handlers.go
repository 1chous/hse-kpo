package httpapi

import (
	"net/http"

	"github.com/1chous/kpo/hw3/internal/application"
	"github.com/1chous/kpo/hw3/internal/domain"
)

func StoreHandler(service *application.Store) http.Handler {
	mux := baseMux()
	mux.HandleFunc("POST /artifacts", func(w http.ResponseWriter, r *http.Request) {
		student, assignment, filename, data, err := readUpload(w, r)
		if err != nil {
			writeError(w, err)
			return
		}
		s, err := service.Upload(student, assignment, filename, data)
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Location", "/artifacts/"+s.ID)
		writeJSON(w, 201, s)
	})
	mux.HandleFunc("GET /artifacts/{id}", func(w http.ResponseWriter, r *http.Request) {
		s, data, err := service.Get(r.PathValue("id"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, domain.Artifact{Submission: s, Content: data})
	})
	mux.HandleFunc("GET /assignments/{assignment}/submissions", func(w http.ResponseWriter, r *http.Request) {
		result, err := service.List(r.PathValue("assignment"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, result)
	})
	return mux
}

func AnalysisHandler(service *application.Analysis) http.Handler {
	mux := baseMux()
	mux.HandleFunc("POST /reports", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			ArtifactID string `json:"artifact_id"`
		}
		if err := decodeJSON(w, r, &input); err != nil {
			writeError(w, err)
			return
		}
		report, err := service.Analyze(r.Context(), input.ArtifactID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, report)
	})
	mux.HandleFunc("GET /reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		report, err := service.Get(r.PathValue("id"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, report)
	})
	mux.HandleFunc("GET /assignments/{assignment}/reports", func(w http.ResponseWriter, r *http.Request) {
		reports, err := service.List(r.PathValue("assignment"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, reports)
	})
	return mux
}

func GatewayHandler(service *application.Gateway, webDir string) http.Handler {
	mux := baseMux()
	mux.HandleFunc("POST /submissions", func(w http.ResponseWriter, r *http.Request) {
		student, assignment, filename, data, err := readUpload(w, r)
		if err != nil {
			writeError(w, err)
			return
		}
		entry, err := service.Submit(r.Context(), student, assignment, filename, data)
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Location", "/reports/"+entry.Submission.ID)
		writeJSON(w, 201, entry)
	})
	mux.HandleFunc("GET /reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		report, err := service.Get(r.Context(), r.PathValue("id"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, report)
	})
	mux.HandleFunc("GET /assignments/{assignment}/reports", func(w http.ResponseWriter, r *http.Request) {
		result, err := service.Summary(r.Context(), r.PathValue("assignment"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, 200, result)
	})
	mux.Handle("GET /", http.FileServer(http.Dir(webDir)))
	return mux
}
