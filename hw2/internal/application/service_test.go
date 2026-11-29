package application_test

import (
	"errors"
	"math"
	"testing"

	"github.com/1chous/kpo/hw2/internal/adapters/memory"
	"github.com/1chous/kpo/hw2/internal/application"
	"github.com/1chous/kpo/hw2/internal/domain"
)

type recordingExporter struct {
	path    string
	results []application.Result
	calls   int
	err     error
}

func (e *recordingExporter) Export(path string, results []application.Result) error {
	e.path = path
	e.results = results
	e.calls++
	return e.err
}

func newService(repository application.Repository, exporter application.Exporter) *application.Service {
	return application.NewService(repository, exporter,
		domain.NewTotalService(domain.MissingAsZero{}),
		domain.NewTotalService(domain.RequireComplete{}))
}

func prepare(t *testing.T, service *application.Service) {
	t.Helper()
	for _, err := range []error{
		service.AddStudent("s2", "Борис"),
		service.AddStudent("s1", "Анна"),
		service.AddCriterion("hw", "Работа", 10, 40),
		service.AddCriterion("exam", "Экзамен", 20, 60),
		service.Grade("s1", "hw", 8),
		service.Grade("s1", "exam", 16),
		service.Grade("s2", "hw", 5),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestScenarioCorrectionCancellationAndExport(t *testing.T) {
	exporter := &recordingExporter{}
	service := newService(memory.NewRepository(), exporter)
	prepare(t, service)
	if err := service.Export(application.Final, "results.csv"); !errors.Is(err, domain.ErrIncomplete) {
		t.Fatalf("неполный окончательный экспорт: %v", err)
	}
	if exporter.calls != 0 {
		t.Fatal("неполный окончательный итог попал в экспорт")
	}
	if err := service.Grade("s2", "exam", 18); err != nil {
		t.Fatal(err)
	}
	if err := service.Grade("s1", "hw", 9); err != nil {
		t.Fatal(err)
	}
	if err := service.Export(application.Final, "results.csv"); err != nil {
		t.Fatal(err)
	}
	if exporter.path != "results.csv" || len(exporter.results) != 2 {
		t.Fatalf("неверная выгрузка: %+v", exporter)
	}
	first, second := exporter.results[0], exporter.results[1]
	if first.StudentID != "s1" || math.Abs(first.Total-8.4) > 1e-9 || first.Graded != 2 || first.Criteria != 2 {
		t.Fatalf("первый итог: %+v", first)
	}
	if second.StudentID != "s2" || math.Abs(second.Total-7.4) > 1e-9 {
		t.Fatalf("второй итог: %+v", second)
	}
	if err := service.Cancel("s1", "exam"); err != nil {
		t.Fatal(err)
	}
	current, err := service.Total("s1", application.Current)
	if err != nil || math.Abs(current.Total-3.6) > 1e-9 || current.Graded != 1 {
		t.Fatalf("итог после отмены: %+v, %v", current, err)
	}
	if _, err := service.Total("s1", application.Final); !errors.Is(err, domain.ErrIncomplete) {
		t.Fatalf("окончательный итог после отмены: %v", err)
	}
}

func TestRejectedCommandDoesNotChangePersistedState(t *testing.T) {
	service := newService(memory.NewRepository(), &recordingExporter{})
	prepare(t, service)
	if err := service.Grade("s1", "hw", 12); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Fatal(err)
	}
	result, err := service.Total("s1", application.Final)
	if err != nil || math.Abs(result.Total-8) > 1e-9 {
		t.Fatalf("неверная команда изменила данные: %+v, %v", result, err)
	}
	if _, err := service.Total("s1", "unknown"); err == nil {
		t.Fatal("неизвестный режим принят")
	}
}

type failingRepository struct {
	inner   application.Repository
	loadErr error
	saveErr error
}

func (r *failingRepository) Load() (*domain.Gradebook, error) {
	if r.loadErr != nil {
		return nil, r.loadErr
	}
	return r.inner.Load()
}

func (r *failingRepository) Save(book *domain.Gradebook) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	return r.inner.Save(book)
}

func TestStorageAndExportFailuresReachCaller(t *testing.T) {
	failure := errors.New("хранилище недоступно")
	repository := &failingRepository{inner: memory.NewRepository()}
	exporter := &recordingExporter{}
	service := newService(repository, exporter)
	prepare(t, service)
	repository.saveErr = failure
	if err := service.Grade("s1", "hw", 9); !errors.Is(err, failure) {
		t.Fatalf("потеряна ошибка сохранения: %v", err)
	}
	result, err := service.Total("s1", application.Current)
	if err != nil || math.Abs(result.Total-8) > 1e-9 {
		t.Fatal("неудачный Save изменил сохранённое состояние")
	}
	repository.loadErr = failure
	if _, err := service.Results(application.Current); !errors.Is(err, failure) {
		t.Fatalf("потеряна ошибка загрузки: %v", err)
	}
	repository.loadErr = nil
	exporter.err = failure
	if err := service.Export(application.Current, "results.csv"); !errors.Is(err, failure) {
		t.Fatalf("потеряна ошибка экспорта: %v", err)
	}
}
