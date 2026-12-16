package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/1chous/kpo/hw3/internal/application"
	"github.com/1chous/kpo/hw3/internal/domain"
)

var storageError = errors.New("disk full")

type brokenArtifacts struct{}

func (brokenArtifacts) Save(domain.Submission, []byte) error { return storageError }
func (brokenArtifacts) Get(string) (domain.Submission, []byte, error) {
	return domain.Submission{}, nil, storageError
}
func (brokenArtifacts) List(string) ([]domain.Submission, error) { return nil, storageError }

type source struct{}

func (source) Upload(context.Context, string, string, string, []byte) (domain.Submission, error) {
	return domain.Submission{ID: "id", AssignmentID: "hw3"}, nil
}
func (source) Get(context.Context, string) (domain.Submission, []byte, error) {
	return domain.Submission{ID: "id", AssignmentID: "hw3", Filename: "main.go"}, []byte("package main\nfunc main() {}"), nil
}
func (source) List(context.Context, string) ([]domain.Submission, error) { return nil, nil }

type brokenReports struct{}

func (brokenReports) Save(domain.Report) error             { return storageError }
func (brokenReports) Get(string) (domain.Report, error)    { return domain.Report{}, storageError }
func (brokenReports) List(string) ([]domain.Report, error) { return nil, storageError }

func TestStorePropagatesPersistenceErrors(t *testing.T) {
	s := application.NewStore(brokenArtifacts{})
	if _, err := s.Upload("s1", "hw3", "main.go", nil); !errors.Is(err, storageError) {
		t.Fatal(err)
	}
	if _, _, err := s.Get("id"); !errors.Is(err, storageError) {
		t.Fatal(err)
	}
	if _, err := s.List("hw3"); !errors.Is(err, storageError) {
		t.Fatal(err)
	}
}

func TestAnalysisDoesNotReturnSuccessWhenReportWasNotSaved(t *testing.T) {
	s := application.NewAnalysis(source{}, brokenReports{})
	report, err := s.Analyze(t.Context(), "id")
	if !errors.Is(err, storageError) || report.Success {
		t.Fatalf("%+v %v", report, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Analyze(ctx, "id"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestInvalidInputIsRejectedBeforeUsingDependencies(t *testing.T) {
	g := application.NewGateway(nil, nil)
	if _, err := g.Submit(t.Context(), "", "hw3", "main.go", nil); !errors.Is(err, domain.ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := g.Summary(t.Context(), "../bad"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatal(err)
	}
}
