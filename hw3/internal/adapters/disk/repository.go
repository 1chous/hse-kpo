package disk

import (
	"cmp"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/1chous/kpo/hw3/internal/domain"
)

type Artifacts struct{ root string }
type Reports struct {
	root string
	mu   sync.Mutex
}

func NewArtifacts(root string) (*Artifacts, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	return &Artifacts{root: root}, nil
}

func NewReports(root string) (*Reports, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	return &Reports{root: root}, nil
}

func (r *Artifacts) Save(s domain.Submission, data []byte) error {
	if err := domain.ValidateID(s.ID); err != nil {
		return err
	}
	temp, err := os.MkdirTemp(r.root, ".upload-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	metadata, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(temp, "metadata.json"), metadata, 0600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(temp, "content"), data, 0600); err != nil {
		return err
	}
	return os.Rename(temp, filepath.Join(r.root, s.ID))
}

func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func (r *Artifacts) Get(id string) (domain.Submission, []byte, error) {
	if err := domain.ValidateID(id); err != nil {
		return domain.Submission{}, nil, err
	}
	var s domain.Submission
	if err := readJSON(filepath.Join(r.root, id, "metadata.json"), &s); err != nil {
		return s, nil, err
	}
	data, err := os.ReadFile(filepath.Join(r.root, id, "content"))
	return s, data, err
}

func (r *Artifacts) List(assignment string) ([]domain.Submission, error) {
	entries, err := os.ReadDir(r.root)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Submission, 0)
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		var s domain.Submission
		if err := readJSON(filepath.Join(r.root, entry.Name(), "metadata.json"), &s); err != nil {
			return nil, err
		}
		if s.AssignmentID == assignment {
			result = append(result, s)
		}
	}
	slices.SortFunc(result, func(a, b domain.Submission) int {
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	return result, nil
}

func (r *Reports) Save(report domain.Report) error {
	if err := domain.ValidateID(report.SubmissionID); err != nil {
		return err
	}
	data, err := json.Marshal(report)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	f, err := os.CreateTemp(r.root, ".report-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(r.root, report.SubmissionID+".json"))
}

func (r *Reports) Get(id string) (domain.Report, error) {
	if err := domain.ValidateID(id); err != nil {
		return domain.Report{}, err
	}
	var report domain.Report
	err := readJSON(filepath.Join(r.root, id+".json"), &report)
	return report, err
}

func (r *Reports) List(assignment string) ([]domain.Report, error) {
	entries, err := os.ReadDir(r.root)
	if err != nil {
		return nil, err
	}
	result := make([]domain.Report, 0)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		var report domain.Report
		if err := readJSON(filepath.Join(r.root, entry.Name()), &report); err != nil {
			return nil, err
		}
		if report.AssignmentID == assignment {
			result = append(result, report)
		}
	}
	slices.SortFunc(result, func(a, b domain.Report) int { return cmp.Compare(a.SubmissionID, b.SubmissionID) })
	return result, nil
}
