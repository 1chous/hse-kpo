package application

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/1chous/kpo/hw3/internal/domain"
)

type ArtifactRepository interface {
	Save(domain.Submission, []byte) error
	Get(string) (domain.Submission, []byte, error)
	List(string) ([]domain.Submission, error)
}

type ReportRepository interface {
	Save(domain.Report) error
	Get(string) (domain.Report, error)
	List(string) ([]domain.Report, error)
}

type StorePort interface {
	Upload(context.Context, string, string, string, []byte) (domain.Submission, error)
	Get(context.Context, string) (domain.Submission, []byte, error)
	List(context.Context, string) ([]domain.Submission, error)
}

type AnalysisPort interface {
	Analyze(context.Context, string) (domain.Report, error)
	Get(context.Context, string) (domain.Report, error)
	List(context.Context, string) ([]domain.Report, error)
}

type Store struct{ repository ArtifactRepository }

func NewStore(repository ArtifactRepository) *Store { return &Store{repository: repository} }

func (s *Store) Upload(student, assignment, filename string, data []byte) (domain.Submission, error) {
	if err := domain.ValidateUpload(student, assignment, filename, len(data)); err != nil {
		return domain.Submission{}, err
	}
	submission := domain.Submission{ID: uuid.New().String(), StudentID: student, AssignmentID: assignment, Filename: filename, Size: len(data), CreatedAt: time.Now().UTC()}
	if err := s.repository.Save(submission, data); err != nil {
		return domain.Submission{}, err
	}
	return submission, nil
}

func (s *Store) Get(id string) (domain.Submission, []byte, error) {
	if err := domain.ValidateID(id); err != nil {
		return domain.Submission{}, nil, err
	}
	return s.repository.Get(id)
}

func (s *Store) List(assignment string) ([]domain.Submission, error) {
	if err := domain.ValidateID(assignment); err != nil {
		return nil, err
	}
	return s.repository.List(assignment)
}

type Analysis struct {
	store   StorePort
	reports ReportRepository
}

func NewAnalysis(store StorePort, reports ReportRepository) *Analysis {
	return &Analysis{store: store, reports: reports}
}

func (a *Analysis) Analyze(ctx context.Context, id string) (domain.Report, error) {
	if err := domain.ValidateID(id); err != nil {
		return domain.Report{}, err
	}
	submission, data, err := a.store.Get(ctx, id)
	if err != nil {
		return domain.Report{}, err
	}
	report := domain.Check(submission, data)
	if err := ctx.Err(); err != nil {
		return domain.Report{}, err
	}
	if err := a.reports.Save(report); err != nil {
		return domain.Report{}, err
	}
	return report, nil
}

func (a *Analysis) Get(id string) (domain.Report, error) {
	if err := domain.ValidateID(id); err != nil {
		return domain.Report{}, err
	}
	return a.reports.Get(id)
}

func (a *Analysis) List(assignment string) ([]domain.Report, error) {
	if err := domain.ValidateID(assignment); err != nil {
		return nil, err
	}
	return a.reports.List(assignment)
}

type SubmissionError struct {
	SubmissionID string
	Cause        error
}

func (e *SubmissionError) Error() string {
	return fmt.Sprintf("файл сохранён, но анализ не завершён: %v", e.Cause)
}
func (e *SubmissionError) Unwrap() error { return e.Cause }

type Gateway struct {
	store    StorePort
	analysis AnalysisPort
}

func NewGateway(store StorePort, analysis AnalysisPort) *Gateway {
	return &Gateway{store: store, analysis: analysis}
}

func (g *Gateway) Submit(ctx context.Context, student, assignment, filename string, data []byte) (domain.Entry, error) {
	if err := domain.ValidateUpload(student, assignment, filename, len(data)); err != nil {
		return domain.Entry{}, err
	}
	submission, err := g.store.Upload(ctx, student, assignment, filename, data)
	if err != nil {
		return domain.Entry{}, err
	}
	report, err := g.analysis.Analyze(ctx, submission.ID)
	if err != nil {
		return domain.Entry{}, &SubmissionError{SubmissionID: submission.ID, Cause: err}
	}
	return domain.Entry{Submission: submission, Report: &report}, nil
}

func (g *Gateway) Get(ctx context.Context, id string) (domain.Report, error) {
	if err := domain.ValidateID(id); err != nil {
		return domain.Report{}, err
	}
	return g.analysis.Get(ctx, id)
}

func (g *Gateway) Summary(ctx context.Context, assignment string) (domain.Summary, error) {
	if err := domain.ValidateID(assignment); err != nil {
		return domain.Summary{}, err
	}
	submissions, err := g.store.List(ctx, assignment)
	if err != nil {
		return domain.Summary{}, err
	}
	reports, err := g.analysis.List(ctx, assignment)
	if err != nil {
		return domain.Summary{}, err
	}
	byID := make(map[string]domain.Report)
	for _, r := range reports {
		byID[r.SubmissionID] = r
	}
	result := domain.Summary{AssignmentID: assignment, Total: len(submissions), Entries: make([]domain.Entry, 0, len(submissions))}
	for _, s := range submissions {
		entry := domain.Entry{Submission: s}
		if r, ok := byID[s.ID]; ok {
			entry.Report = &r
			if r.Success {
				result.Passed++
			} else {
				result.Failed++
			}
		} else {
			result.Pending++
		}
		result.Entries = append(result.Entries, entry)
	}
	return result, nil
}
