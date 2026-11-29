package domain

import "fmt"

type MissingScorePolicy interface {
	Score(criterion Criterion) (float64, error)
}

type MissingAsZero struct{}

func (MissingAsZero) Score(Criterion) (float64, error) {
	return 0, nil
}

type RequireComplete struct{}

func (RequireComplete) Score(criterion Criterion) (float64, error) {
	return 0, fmt.Errorf("%w: нет оценки по критерию %q", ErrIncomplete, criterion.ID())
}

type TotalService struct {
	missing MissingScorePolicy
}

func NewTotalService(missing MissingScorePolicy) *TotalService {
	return &TotalService{missing: missing}
}

func (s *TotalService) Calculate(student Student, rubric Rubric) (float64, error) {
	if len(rubric.criteria) == 0 {
		return 0, ErrEmptyRubric
	}
	if s.missing == nil {
		return 0, fmt.Errorf("%w: не выбрана политика отсутствующих оценок", ErrInvalidValue)
	}
	var totalWeight float64
	for _, criterion := range rubric.criteria {
		totalWeight += criterion.weight
	}
	var total float64
	for _, criterion := range rubric.criteria {
		var value float64
		if evaluation, exists := student.evaluation(criterion.id); exists {
			value = evaluation.score.value
		} else {
			var err error
			value, err = s.missing.Score(criterion)
			if err != nil {
				return 0, err
			}
		}
		if !finite(value) || value < 0 || value > criterion.maxScore {
			return 0, ErrScoreOutOfRange
		}
		total += (value / criterion.maxScore) * (criterion.weight / totalWeight) * 10
	}
	return min(10, max(0, total)), nil
}
