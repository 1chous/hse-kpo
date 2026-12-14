package domain

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

var (
	ErrInvalidValue    = errors.New("некорректное значение")
	ErrDuplicate       = errors.New("объект уже существует")
	ErrNotFound        = errors.New("объект не найден")
	ErrScoreOutOfRange = errors.New("балл вне диапазона критерия")
	ErrEmptyRubric     = errors.New("рубрикатор пуст")
	ErrIncomplete     = errors.New("выставлены не все оценки")
)

func validID(id string) bool {
	return id != "" && len(strings.Fields(id)) == 1 && strings.TrimSpace(id) == id
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

type Score struct {
	value float64
}

func NewScore(value float64) (Score, error) {
	if !finite(value) || value < 0 {
		return Score{}, fmt.Errorf("%w: балл должен быть конечным неотрицательным числом", ErrInvalidValue)
	}
	return Score{value: value}, nil
}

func (s Score) Value() float64 {
	return s.value
}

type Criterion struct {
	id       string
	name     string
	maxScore float64
	weight   float64
}

func NewCriterion(id, name string, maxScore, weight float64) (Criterion, error) {
	c := Criterion{id: id, name: strings.TrimSpace(name), maxScore: maxScore, weight: weight}
	if err := c.validate(); err != nil {
		return Criterion{}, err
	}
	return c, nil
}

func (c Criterion) validate() error {
	if !validID(c.id) || c.name == "" {
		return fmt.Errorf("%w: нужны идентификатор без пробелов и название критерия", ErrInvalidValue)
	}
	if !finite(c.maxScore) || c.maxScore <= 0 || !finite(c.weight) || c.weight <= 0 {
		return fmt.Errorf("%w: максимум и вес должны быть конечными положительными числами", ErrInvalidValue)
	}
	return nil
}

func (c Criterion) ID() string {
	return c.id
}

func (c Criterion) Name() string {
	return c.name
}

func (c Criterion) MaxScore() float64 {
	return c.maxScore
}

func (c Criterion) Weight() float64 {
	return c.weight
}

type Rubric struct {
	criteria []Criterion
}

func (r Rubric) Criteria() []Criterion {
	return slices.Clone(r.criteria)
}

func (r Rubric) Criterion(id string) (Criterion, error) {
	for _, criterion := range r.criteria {
		if criterion.id == id {
			return criterion, nil
		}
	}
	return Criterion{}, fmt.Errorf("%w: критерий %q", ErrNotFound, id)
}

type RubricBuilder struct {
	criteria []Criterion
	err      error
}

func NewRubricBuilder() *RubricBuilder {
	return &RubricBuilder{}
}

func (b *RubricBuilder) Add(criterion Criterion) *RubricBuilder {
	if b.err != nil {
		return b
	}
	if err := criterion.validate(); err != nil {
		b.err = err
		return b
	}
	for _, existing := range b.criteria {
		if existing.id == criterion.id {
			b.err = fmt.Errorf("%w: критерий %q", ErrDuplicate, criterion.id)
			return b
		}
	}
	b.criteria = append(b.criteria, criterion)
	return b
}

func (b *RubricBuilder) Build() (Rubric, error) {
	if b.err != nil {
		return Rubric{}, b.err
	}
	if len(b.criteria) == 0 {
		return Rubric{}, ErrEmptyRubric
	}
	var totalWeight float64
	for _, criterion := range b.criteria {
		totalWeight += criterion.weight
	}
	if !finite(totalWeight) {
		return Rubric{}, fmt.Errorf("%w: сумма весов слишком велика", ErrInvalidValue)
	}
	return Rubric{criteria: slices.Clone(b.criteria)}, nil
}

type Evaluation struct {
	criterionID string
	score       Score
}

func (e Evaluation) CriterionID() string {
	return e.criterionID
}

func (e Evaluation) Score() Score {
	return e.score
}

func (r Rubric) Evaluate(criterionID string, value float64) (Evaluation, error) {
	criterion, err := r.Criterion(criterionID)
	if err != nil {
		return Evaluation{}, err
	}
	score, err := NewScore(value)
	if err != nil {
		return Evaluation{}, err
	}
	if score.value > criterion.maxScore {
		return Evaluation{}, fmt.Errorf("%w: допустимо от 0 до %g", ErrScoreOutOfRange, criterion.maxScore)
	}
	return Evaluation{criterionID: criterionID, score: score}, nil
}

type Student struct {
	id          string
	name        string
	evaluations []Evaluation
}

func NewStudent(id, name string) (Student, error) {
	name = strings.TrimSpace(name)
	if !validID(id) || name == "" {
		return Student{}, fmt.Errorf("%w: нужны идентификатор без пробелов и имя студента", ErrInvalidValue)
	}
	return Student{id: id, name: name}, nil
}

func (s Student) ID() string {
	return s.id
}

func (s Student) Name() string {
	return s.name
}

func (s Student) Evaluations() []Evaluation {
	return slices.Clone(s.evaluations)
}

func (s Student) evaluation(criterionID string) (Evaluation, bool) {
	for _, evaluation := range s.evaluations {
		if evaluation.criterionID == criterionID {
			return evaluation, true
		}
	}
	return Evaluation{}, false
}

func (s *Student) grade(rubric Rubric, criterionID string, value float64) error {
	evaluation, err := rubric.Evaluate(criterionID, value)
	if err != nil {
		return err
	}
	for i, existing := range s.evaluations {
		if existing.criterionID == criterionID {
			s.evaluations[i] = evaluation
			return nil
		}
	}
	s.evaluations = append(s.evaluations, evaluation)
	return nil
}

func (s *Student) cancel(criterionID string) error {
	for i, evaluation := range s.evaluations {
		if evaluation.criterionID == criterionID {
			s.evaluations = slices.Delete(s.evaluations, i, i+1)
			return nil
		}
	}
	return fmt.Errorf("%w: оценка по критерию %q", ErrNotFound, criterionID)
}

func (s Student) clone() Student {
	s.evaluations = slices.Clone(s.evaluations)
	return s
}

type Gradebook struct {
	students map[string]Student
	rubric   Rubric
}

func NewGradebook() *Gradebook {
	return &Gradebook{students: make(map[string]Student)}
}

func (g *Gradebook) AddStudent(id, name string) error {
	student, err := NewStudent(id, name)
	if err != nil {
		return err
	}
	if _, exists := g.students[id]; exists {
		return fmt.Errorf("%w: студент %q", ErrDuplicate, id)
	}
	if g.students == nil {
		g.students = make(map[string]Student)
	}
	g.students[id] = student
	return nil
}

func (g *Gradebook) AddCriterion(id, name string, maxScore, weight float64) error {
	criterion, err := NewCriterion(id, name, maxScore, weight)
	if err != nil {
		return err
	}
	builder := NewRubricBuilder()
	for _, existing := range g.rubric.criteria {
		builder.Add(existing)
	}
	rubric, err := builder.Add(criterion).Build()
	if err != nil {
		return err
	}
	g.rubric = rubric
	return nil
}

func (g *Gradebook) Student(id string) (Student, error) {
	student, exists := g.students[id]
	if !exists {
		return Student{}, fmt.Errorf("%w: студент %q", ErrNotFound, id)
	}
	return student.clone(), nil
}

func (g *Gradebook) Students() []Student {
	students := make([]Student, 0, len(g.students))
	for student := range maps.Values(g.students) {
		students = append(students, student.clone())
	}
	slices.SortFunc(students, func(a, b Student) int {
		return cmp.Compare(a.id, b.id)
	})
	return students
}

func (g *Gradebook) Rubric() Rubric {
	return g.rubric
}

func (g *Gradebook) Grade(studentID, criterionID string, value float64) error {
	student, err := g.Student(studentID)
	if err != nil {
		return err
	}
	if err := student.grade(g.rubric, criterionID, value); err != nil {
		return err
	}
	g.students[studentID] = student
	return nil
}

func (g *Gradebook) Cancel(studentID, criterionID string) error {
	student, err := g.Student(studentID)
	if err != nil {
		return err
	}
	if err := student.cancel(criterionID); err != nil {
		return err
	}
	g.students[studentID] = student
	return nil
}

func (g *Gradebook) Clone() *Gradebook {
	copy := NewGradebook()
	copy.rubric = g.rubric
	for id, student := range g.students {
		copy.students[id] = student.clone()
	}
	return copy
}
