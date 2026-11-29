package application

import (
	"fmt"

	"github.com/1chous/kpo/hw2/internal/domain"
)

type Repository interface {
	Load() (*domain.Gradebook, error)
	Save(gradebook *domain.Gradebook) error
}

type Exporter interface {
	Export(path string, results []Result) error
}

type Mode string

const (
	Current Mode = "current"
	Final   Mode = "final"
)

type Result struct {
	StudentID string
	Name      string
	Total     float64
	Graded    int
	Criteria  int
	Mode      Mode
}

type Service struct {
	repository Repository
	exporter   Exporter
	current    *domain.TotalService
	final      *domain.TotalService
}

func NewService(repository Repository, exporter Exporter, current, final *domain.TotalService) *Service {
	return &Service{repository: repository, exporter: exporter, current: current, final: final}
}

func (s *Service) update(change func(*domain.Gradebook) error) error {
	gradebook, err := s.repository.Load()
	if err != nil {
		return err
	}
	if err := change(gradebook); err != nil {
		return err
	}
	return s.repository.Save(gradebook)
}

func (s *Service) AddStudent(id, name string) error {
	return s.update(func(gradebook *domain.Gradebook) error {
		return gradebook.AddStudent(id, name)
	})
}

func (s *Service) AddCriterion(id, name string, maxScore, weight float64) error {
	return s.update(func(gradebook *domain.Gradebook) error {
		return gradebook.AddCriterion(id, name, maxScore, weight)
	})
}

func (s *Service) Grade(studentID, criterionID string, score float64) error {
	return s.update(func(gradebook *domain.Gradebook) error {
		return gradebook.Grade(studentID, criterionID, score)
	})
}

func (s *Service) Cancel(studentID, criterionID string) error {
	return s.update(func(gradebook *domain.Gradebook) error {
		return gradebook.Cancel(studentID, criterionID)
	})
}

func (s *Service) Students() ([]domain.Student, error) {
	gradebook, err := s.repository.Load()
	if err != nil {
		return nil, err
	}
	return gradebook.Students(), nil
}

func (s *Service) Criteria() ([]domain.Criterion, error) {
	gradebook, err := s.repository.Load()
	if err != nil {
		return nil, err
	}
	return gradebook.Rubric().Criteria(), nil
}

func (s *Service) Evaluations(studentID string) ([]domain.Evaluation, error) {
	gradebook, err := s.repository.Load()
	if err != nil {
		return nil, err
	}
	student, err := gradebook.Student(studentID)
	if err != nil {
		return nil, err
	}
	return student.Evaluations(), nil
}

func (s *Service) calculator(mode Mode) (*domain.TotalService, error) {
	switch mode {
	case Current:
		return s.current, nil
	case Final:
		return s.final, nil
	default:
		return nil, fmt.Errorf("неизвестный режим %q: используйте current или final", mode)
	}
}

func makeResult(student domain.Student, rubric domain.Rubric, total float64, mode Mode) Result {
	return Result{
		StudentID: student.ID(),
		Name:      student.Name(),
		Total:     total,
		Graded:    len(student.Evaluations()),
		Criteria:  len(rubric.Criteria()),
		Mode:      mode,
	}
}

func (s *Service) Total(studentID string, mode Mode) (Result, error) {
	calculator, err := s.calculator(mode)
	if err != nil {
		return Result{}, err
	}
	gradebook, err := s.repository.Load()
	if err != nil {
		return Result{}, err
	}
	student, err := gradebook.Student(studentID)
	if err != nil {
		return Result{}, err
	}
	rubric := gradebook.Rubric()
	total, err := calculator.Calculate(student, rubric)
	if err != nil {
		return Result{}, err
	}
	return makeResult(student, rubric, total, mode), nil
}

func (s *Service) Results(mode Mode) ([]Result, error) {
	calculator, err := s.calculator(mode)
	if err != nil {
		return nil, err
	}
	gradebook, err := s.repository.Load()
	if err != nil {
		return nil, err
	}
	rubric := gradebook.Rubric()
	if len(rubric.Criteria()) == 0 {
		return nil, domain.ErrEmptyRubric
	}
	results := make([]Result, 0)
	for _, student := range gradebook.Students() {
		total, err := calculator.Calculate(student, rubric)
		if err != nil {
			return nil, fmt.Errorf("студент %s: %w", student.ID(), err)
		}
		results = append(results, makeResult(student, rubric, total, mode))
	}
	return results, nil
}

func (s *Service) Export(mode Mode, path string) error {
	results, err := s.Results(mode)
	if err != nil {
		return err
	}
	return s.exporter.Export(path, results)
}
