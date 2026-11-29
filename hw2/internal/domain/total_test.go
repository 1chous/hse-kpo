package domain_test

import (
	"errors"
	"math"
	"testing"

	"github.com/1chous/kpo/hw2/internal/domain"
)

func TestWeightedTotalUsesMaximumAndRelativeWeights(t *testing.T) {
	for _, test := range []struct {
		name string
		hw   float64
		exam float64
		want float64
	}{
		{"zero", 0, 0, 0},
		{"maximum", 10, 20, 10},
		{"equal fractions", 8, 16, 8},
		{"different fractions", 5, 18, 7.4},
	} {
		t.Run(test.name, func(t *testing.T) {
			book := gradebook(t)
			if err := book.Grade("s1", "hw", test.hw); err != nil {
				t.Fatal(err)
			}
			if err := book.Grade("s1", "exam", test.exam); err != nil {
				t.Fatal(err)
			}
			student, _ := book.Student("s1")
			service := domain.NewTotalService(domain.RequireComplete{})
			got, err := service.Calculate(student, book.Rubric())
			if err != nil || math.Abs(got-test.want) > 1e-9 {
				t.Fatalf("итог=%g, ошибка=%v, ожидалось %g", got, err, test.want)
			}
		})
	}
}

func TestMissingScorePoliciesAndRecalculation(t *testing.T) {
	book := gradebook(t)
	current := domain.NewTotalService(domain.MissingAsZero{})
	final := domain.NewTotalService(domain.RequireComplete{})
	assertCurrent := func(want float64) {
		t.Helper()
		student, _ := book.Student("s1")
		got, err := current.Calculate(student, book.Rubric())
		if err != nil || math.Abs(got-want) > 1e-9 {
			t.Fatalf("итог=%g, ошибка=%v, ожидалось %g", got, err, want)
		}
	}
	assertCurrent(0)
	if err := book.Grade("s1", "hw", 9); err != nil {
		t.Fatal(err)
	}
	assertCurrent(3.6)
	student, _ := book.Student("s1")
	if _, err := final.Calculate(student, book.Rubric()); !errors.Is(err, domain.ErrIncomplete) {
		t.Fatalf("окончательный итог без всех оценок: %v", err)
	}
	if err := book.Grade("s1", "exam", 16); err != nil {
		t.Fatal(err)
	}
	assertCurrent(8.4)
	if err := book.Cancel("s1", "exam"); err != nil {
		t.Fatal(err)
	}
	assertCurrent(3.6)
	oldRubric := book.Rubric()
	if err := book.AddCriterion("project", "Проект", 10, 5); err != nil {
		t.Fatal(err)
	}
	assertCurrent(1.8)
	if len(oldRubric.Criteria()) != 2 {
		t.Fatal("добавление критерия изменило прежний рубрикатор")
	}
}

func TestTotalRejectsEmptyRubric(t *testing.T) {
	student, err := domain.NewStudent("s1", "Анна")
	if err != nil {
		t.Fatal(err)
	}
	_, err = domain.NewTotalService(domain.MissingAsZero{}).Calculate(student, domain.Rubric{})
	if !errors.Is(err, domain.ErrEmptyRubric) {
		t.Fatalf("ожидался ErrEmptyRubric, получено %v", err)
	}
}
