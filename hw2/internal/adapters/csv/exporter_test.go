package csv_test

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	csvadapter "github.com/1chous/kpo/hw2/internal/adapters/csv"
	"github.com/1chous/kpo/hw2/internal/application"
)

func TestExporterWritesCSVAndDoesNotOverwriteExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.csv")
	results := []application.Result{{
		StudentID: "s1",
		Name:      "Анна, \"Аня\" Иванова",
		Total:     8.4,
		Graded:    2,
		Criteria:  2,
		Mode:      application.Final,
	}}
	exporter := csvadapter.Exporter{}
	if err := exporter.Export(path, results); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	records, readErr := csv.NewReader(file).ReadAll()
	closeErr := file.Close()
	if err := errors.Join(readErr, closeErr); err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || !slices.Equal(records[1], []string{"s1", results[0].Name, "8.40", "2", "2", "final"}) {
		t.Fatalf("неверный CSV: %v", records)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := exporter.Export(path, nil); !errors.Is(err, os.ErrExist) {
		t.Fatalf("повторный экспорт должен вернуть ErrExist: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(before) != string(after) {
		t.Fatalf("повторный экспорт изменил файл: %v", err)
	}
}

func TestExporterReturnsPathError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "results.csv")
	if err := (csvadapter.Exporter{}).Export(path, nil); err == nil {
		t.Fatal("ожидалась ошибка несуществующего каталога")
	}
}
