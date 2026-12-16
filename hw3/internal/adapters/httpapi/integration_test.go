package httpapi_test

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/1chous/kpo/hw3/internal/adapters/disk"
	"github.com/1chous/kpo/hw3/internal/adapters/httpapi"
	"github.com/1chous/kpo/hw3/internal/application"
	"github.com/1chous/kpo/hw3/internal/domain"
)

type system struct {
	gateway      *httptest.Server
	storeDown    atomic.Bool
	analysisDown atomic.Bool
	analyze      http.Handler
}

func client(t *testing.T, base, name string) *httpapi.Client {
	t.Helper()
	c, err := httpapi.NewClient(base, name, &http.Client{Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newSystem(t *testing.T) *system {
	t.Helper()
	s := &system{}
	repository, err := disk.NewArtifacts(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	storeHandler := httpapi.StoreHandler(application.NewStore(repository))
	store := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.storeDown.Load() {
			http.Error(w, "Store offline", 503)
			return
		}
		storeHandler.ServeHTTP(w, r)
	}))
	t.Cleanup(store.Close)
	storeClient := httpapi.StoreClient{Client: client(t, store.URL, "Store")}
	reports, err := disk.NewReports(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.analyze = httpapi.AnalysisHandler(application.NewAnalysis(storeClient, reports))
	analyze := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.analysisDown.Load() {
			http.Error(w, "Analyze offline", 503)
			return
		}
		s.analyze.ServeHTTP(w, r)
	}))
	t.Cleanup(analyze.Close)
	gateway := application.NewGateway(storeClient, httpapi.AnalysisClient{Client: client(t, analyze.URL, "Analyze")})
	s.gateway = httptest.NewServer(httpapi.GatewayHandler(gateway, "../../../web"))
	t.Cleanup(s.gateway.Close)
	return s
}

func uploadRequest(t *testing.T, base, filename string, data []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if err := w.WriteField("student_id", "s1"); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteField("assignment_id", "hw3"); err != nil {
		t.Fatal(err)
	}
	f, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	response, err := http.Post(base+"/submissions", w.FormDataContentType(), &body)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })
	return response
}

func decode[T any](t *testing.T, response *http.Response, status int) T {
	t.Helper()
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != status {
		t.Fatalf("статус %d, ожидался %d; %s", response.StatusCode, status, data)
	}
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	return result
}

func get(t *testing.T, url string) *http.Response {
	t.Helper()
	r, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func post(t *testing.T, url string, body io.Reader) *http.Response {
	t.Helper()
	r, err := http.Post(url, "application/json", body)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestEndToEndUploadReportSummary(t *testing.T) {
	s := newSystem(t)
	base := s.gateway.URL
	data := []byte("package main\nfunc main() {}")
	entry := decode[domain.Entry](t, uploadRequest(t, base, "main.go", data), 201)
	if entry.Report == nil || !entry.Report.Success || entry.Submission.StudentID != "s1" {
		t.Fatalf("%+v", entry)
	}
	failed := decode[domain.Entry](t, uploadRequest(t, base, "empty.go", nil), 201)
	if failed.Report == nil || failed.Report.Success {
		t.Fatalf("%+v", failed)
	}
	report := decode[domain.Report](t, get(t, base+"/reports/"+entry.Submission.ID), 200)
	if !report.Success || report.SubmissionID != entry.Submission.ID {
		t.Fatalf("%+v", report)
	}
	summary := decode[domain.Summary](t, get(t, base+"/assignments/hw3/reports"), 200)
	if summary.Total != 2 || summary.Passed != 1 || summary.Failed != 1 || summary.Pending != 0 {
		t.Fatalf("%+v", summary)
	}
	empty := decode[domain.Summary](t, get(t, base+"/assignments/other/reports"), 200)
	if empty.Total != 0 || empty.Entries == nil {
		t.Fatalf("%+v", empty)
	}
	decode[httpapi.APIError](t, get(t, base+"/reports/unknown"), 404)
}

func TestAnalyzeOutageKeepsSubmission(t *testing.T) {
	s := newSystem(t)
	s.analysisDown.Store(true)
	err := decode[httpapi.APIError](t, uploadRequest(t, s.gateway.URL, "main.go", []byte("package main\nfunc main() {}")), 503)
	if err.SubmissionID == "" || !strings.Contains(err.Message, "Analyze") {
		t.Fatalf("%+v", err)
	}
	s.analysisDown.Store(false)
	summary := decode[domain.Summary](t, get(t, s.gateway.URL+"/assignments/hw3/reports"), 200)
	if summary.Pending != 1 || summary.Total != 1 || summary.Entries[0].Report != nil {
		t.Fatalf("%+v", summary)
	}

}

func TestStoreOutageReturnsUsefulErrorWithoutSubmission(t *testing.T) {
	s := newSystem(t)
	s.storeDown.Store(true)
	err := decode[httpapi.APIError](t, uploadRequest(t, s.gateway.URL, "main.go", []byte("package main")), 503)
	if err.SubmissionID != "" || !strings.Contains(err.Message, "Store") {
		t.Fatalf("%+v", err)
	}
	s.storeDown.Store(false)
	summary := decode[domain.Summary](t, get(t, s.gateway.URL+"/assignments/hw3/reports"), 200)
	if summary.Total != 0 {
		t.Fatal("сохранена сдача при отказе Store")
	}
}

func TestUploadAndJSONRejectInvalidInput(t *testing.T) {
	s := newSystem(t)
	decode[httpapi.APIError](t, uploadRequest(t, s.gateway.URL, "big.go", bytes.Repeat([]byte("x"), domain.MaxFileSize+1)), 413)
	decode[httpapi.APIError](t, post(t, s.gateway.URL+"/submissions", strings.NewReader("not multipart")), 400)
	for _, data := range []string{`{}`, `{"artifact_id":"../outside"}`, `{"artifact_id":"id","extra":1}`, `{"artifact_id":"id"} {}`, `{"artifact_id":"id","artifact_id":"other"}`} {
		w := httptest.NewRecorder()
		s.analyze.ServeHTTP(w, httptest.NewRequest("POST", "/reports", strings.NewReader(data)))
		if w.Code != 400 {
			t.Fatalf("%s -> %d %s", data, w.Code, w.Body)
		}
	}
}

func TestUpstreamTimeoutDisconnectAndMalformedResponse(t *testing.T) {
	for _, tc := range []struct {
		name     string
		handler  http.HandlerFunc
		expected int
	}{
		{"timeout", func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, 504},
		{"bad json", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("not json")) }, 502},
		{"internal", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "failure", 500) }, 502},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(tc.handler)
			defer upstream.Close()
			c, err := httpapi.NewClient(upstream.URL, "Analyze", &http.Client{Timeout: 50 * time.Millisecond})
			if err != nil {
				t.Fatal(err)
			}
			gateway := application.NewGateway(nil, httpapi.AnalysisClient{Client: c})
			w := httptest.NewRecorder()
			httpapi.GatewayHandler(gateway, "").ServeHTTP(w, httptest.NewRequest("GET", "/reports/id", nil))
			if w.Code != tc.expected || !strings.Contains(w.Body.String(), "Analyze") {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
		})
	}
	upstream := httptest.NewServer(http.NotFoundHandler())
	url := upstream.URL
	upstream.Close()
	c := httpapi.AnalysisClient{Client: client(t, url, "Analyze")}
	if _, err := c.Get(t.Context(), "id"); err == nil {
		t.Fatal("соединение неожиданно установлено")
	}
}

func TestStaticUIAndAPIDocumentation(t *testing.T) {
	s := newSystem(t)
	for _, path := range []string{"/", "/app.js", "/style.css"} {
		r := get(t, s.gateway.URL+path)
		data, err := io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil || r.StatusCode != 200 || len(data) == 0 {
			t.Fatalf("%s: %d %v", path, r.StatusCode, err)
		}
	}
	data, err := os.ReadFile("../../../docs/postman.json")
	if err != nil {
		t.Fatal(err)
	}
	var collection struct {
		Item []any `json:"item"`
	}
	if err := json.Unmarshal(data, &collection); err != nil || len(collection.Item) == 0 {
		t.Fatalf("неверная коллекция: %v", err)
	}
}
