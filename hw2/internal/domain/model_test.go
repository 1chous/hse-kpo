package domain_test

import (
	"errors"
	"math"
	"testing"

	"github.com/1chous/kpo/hw2/internal/domain"
)

func gradebook(t *testing.T) *domain.Gradebook {
	t.Helper()
	book := domain.NewGradebook()
	if err := book.AddStudent("s1", "Анна Иванова"); err != nil {
		t.Fatal(err)
	}
	if err := book.AddCriterion("hw", "Работа", 10, 2); err != nil {
		t.Fatal(err)
	}
	if err := book.AddCriterion("exam", "Экзамен", 20, 3); err != nil {
		t.Fatal(err)
	}
	return book
}

func TestScoreValidation(t *testing.T) {
	for _, test := range []struct {
		name  string
		value float64
		valid bool
	}{
		{"zero", 0, true},
		{"fraction", 8.5, true},
		{"negative", -1, false},
		{"nan", math.NaN(), false},
		{"positive infinity", math.Inf(1), false},
		{"negative infinity", math.Inf(-1), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			score, err := domain.NewScore(test.value)
			if test.valid {
				if err != nil || score.Value() != test.value {
					t.Fatalf("score=%v, err=%v", score.Value(), err)
				}
			} else if !errors.Is(err, domain.ErrInvalidValue) {
				t.Fatalf("ожидался ErrInvalidValue, получено %v", err)
			}
		})
	}
	first, _ := domain.NewScore(5)
	second, _ := domain.NewScore(5)
	if first != second {
		t.Fatal("одинаковые значения Score должны быть равны")
	}
}

func TestCriterionValidation(t *testing.T) {
	for _, test := range []struct {
		name   string
		id     string
		title  string
		max    float64
		weight float64
	}{
		{"empty id", "", "Работа", 10, 1},
		{"spaces in id", "a b", "Работа", 10, 1},
		{"empty name", "hw", "  ", 10, 1},
		{"zero maximum", "hw", "Работа", 0, 1},
		{"negative maximum", "hw", "Работа", -10, 1},
		{"zero weight", "hw", "Работа", 10, 0},
		{"negative weight", "hw", "Работа", 10, -1},
		{"nan maximum", "hw", "Работа", math.NaN(), 1},
		{"infinite weight", "hw", "Работа", 10, math.Inf(1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := domain.NewCriterion(test.id, test.title, test.max, test.weight)
			if !errors.Is(err, domain.ErrInvalidValue) {
				t.Fatalf("ожидался ErrInvalidValue, получено %v", err)
			}
		})
	}
}

func TestStudentIdentityAndValidation(t *testing.T) {
	for _, test := range []struct{ id, name string }{
		{"", "Анна"}, {"s 1", "Анна"}, {" s1", "Анна"}, {"s1", "  "},
	} {
		if _, err := domain.NewStudent(test.id, test.name); !errors.Is(err, domain.ErrInvalidValue) {
			t.Fatalf("id=%q, name=%q: %v", test.id, test.name, err)
		}
	}
	book := gradebook(t)
	if err := book.AddStudent("s1", "Другое имя"); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("ожидался отказ дубликату: %v", err)
	}
	student, err := book.Student("s1")
	if err != nil || student.Name() != "Анна Иванова" {
		t.Fatalf("дубликат изменил студента: %v, %v", student, err)
	}
}

func TestBuilderValidatesAndSeparatesSnapshots(t *testing.T) {
	if _, err := domain.NewRubricBuilder().Build(); !errors.Is(err, domain.ErrEmptyRubric) {
		t.Fatalf("пустой рубрикатор: %v", err)
	}
	hw, err := domain.NewCriterion("hw", "Работа", 10, 2)
	if err != nil {
		t.Fatal(err)
	}
	exam, err := domain.NewCriterion("exam", "Экзамен", 20, 3)
	if err != nil {
		t.Fatal(err)
	}
	builder := domain.NewRubricBuilder().Add(hw)
	first, err := builder.Build()
	if err != nil {
		t.Fatal(err)
	}
	second, err := builder.Add(exam).Build()
	if err != nil || len(first.Criteria()) != 1 || len(second.Criteria()) != 2 {
		t.Fatalf("Build изменил предыдущий результат: %v", err)
	}
	if _, err := builder.Add(hw).Build(); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("дубликат критерия: %v", err)
	}
	if _, err := domain.NewRubricBuilder().Add(domain.Criterion{}).Build(); !errors.Is(err, domain.ErrInvalidValue) {
		t.Fatalf("нулевой Criterion: %v", err)
	}
	large, _ := domain.NewCriterion("a", "A", 10, math.MaxFloat64)
	other, _ := domain.NewCriterion("b", "B", 10, math.MaxFloat64)
	if _, err := domain.NewRubricBuilder().Add(large).Add(other).Build(); !errors.Is(err, domain.ErrInvalidValue) {
		t.Fatalf("переполнение весов: %v", err)
	}
}

func TestRejectedGradeKeepsPreviousEvaluation(t *testing.T) {
	for _, test := range []struct {
		name      string
		student   string
		criterion string
		score     float64
		want      error
	}{
		{"above maximum", "s1", "hw", 11, domain.ErrScoreOutOfRange},
		{"negative", "s1", "hw", -1, domain.ErrInvalidValue},
		{"nan", "s1", "hw", math.NaN(), domain.ErrInvalidValue},
		{"infinite", "s1", "hw", math.Inf(1), domain.ErrInvalidValue},
		{"unknown criterion", "s1", "unknown", 5, domain.ErrNotFound},
		{"unknown student", "unknown", "hw", 5, domain.ErrNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			book := gradebook(t)
			if err := book.Grade("s1", "hw", 4); err != nil {
				t.Fatal(err)
			}
			if err := book.Grade(test.student, test.criterion, test.score); !errors.Is(err, test.want) {
				t.Fatalf("ожидалось %v, получено %v", test.want, err)
			}
			student, err := book.Student("s1")
			if err != nil {
				t.Fatal(err)
			}
			evaluations := student.Evaluations()
			if len(evaluations) != 1 || evaluations[0].Score().Value() != 4 {
				t.Fatalf("некорректная операция изменила оценки: %v", evaluations)
			}
		})
	}
}

func TestGradeBoundariesCorrectionAndCancellation(t *testing.T) {
	book := gradebook(t)
	for _, score := range []float64{0, 10, 7.5} {
		if err := book.Grade("s1", "hw", score); err != nil {
			t.Fatal(err)
		}
		student, _ := book.Student("s1")
		values := student.Evaluations()
		if len(values) != 1 || values[0].Score().Value() != score {
			t.Fatalf("исправление создало лишнюю оценку: %v", values)
		}
	}
	if err := book.Cancel("s1", "hw"); err != nil {
		t.Fatal(err)
	}
	student, _ := book.Student("s1")
	if len(student.Evaluations()) != 0 {
		t.Fatal("оценка осталась после отмены")
	}
	if err := book.Cancel("s1", "hw"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("повторная отмена: %v", err)
	}
}

func TestReturnedCollectionsAndCloneCannotMutateGradebook(t *testing.T) {
	book := gradebook(t)
	if err := book.Grade("s1", "hw", 7); err != nil {
		t.Fatal(err)
	}
	students := book.Students()
	students[0] = domain.Student{}
	student, _ := book.Student("s1")
	evaluations := student.Evaluations()
	evaluations[0] = domain.Evaluation{}
	criteria := book.Rubric().Criteria()
	criteria[0] = domain.Criterion{}
	clone := book.Clone()
	if err := clone.Grade("s1", "hw", 3); err != nil {
		t.Fatal(err)
	}
	if err := clone.Cancel("s1", "hw"); err != nil {
		t.Fatal(err)
	}
	student, _ = book.Student("s1")
	if student.Name() != "Анна Иванова" || student.Evaluations()[0].Score().Value() != 7 {
		t.Fatal("внешняя коллекция или клон изменили исходный агрегат")
	}
	if book.Rubric().Criteria()[0].ID() != "hw" {
		t.Fatal("внешняя коллекция изменила рубрикатор")
	}
}
