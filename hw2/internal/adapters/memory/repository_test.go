package memory_test

import (
	"errors"
	"testing"

	"github.com/1chous/kpo/hw2/internal/adapters/memory"
	"github.com/1chous/kpo/hw2/internal/domain"
)

func TestRepositoryIsolatesLoadedAndSavedState(t *testing.T) {
	repository := memory.NewRepository()
	book, err := repository.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := book.AddStudent("s1", "Анна"); err != nil {
		t.Fatal(err)
	}
	beforeSave, _ := repository.Load()
	if _, err := beforeSave.Student("s1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("изменение загруженного агрегата сохранилось без Save")
	}
	if err := repository.Save(book); err != nil {
		t.Fatal(err)
	}
	if err := book.AddStudent("s2", "Борис"); err != nil {
		t.Fatal(err)
	}
	saved, _ := repository.Load()
	if _, err := saved.Student("s1"); err != nil {
		t.Fatal("Save потерял студента")
	}
	if _, err := saved.Student("s2"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("изменение после Save затронуло сохранённый снимок")
	}
}
