package cli_test

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/1chous/kpo/hw2/internal/adapters/cli"
	csvadapter "github.com/1chous/kpo/hw2/internal/adapters/csv"
	"github.com/1chous/kpo/hw2/internal/adapters/memory"
	"github.com/1chous/kpo/hw2/internal/application"
	"github.com/1chous/kpo/hw2/internal/domain"
)

func console(out *bytes.Buffer) *cli.Console {
	service := application.NewService(memory.NewRepository(), csvadapter.Exporter{},
		domain.NewTotalService(domain.MissingAsZero{}),
		domain.NewTotalService(domain.RequireComplete{}))
	return cli.NewConsole(service, out)
}

func TestInteractiveInputContinuesAfterErrors(t *testing.T) {
	var out bytes.Buffer
	input := strings.NewReader("\nunknown\nstudent s1 Анна Иванова\ncriterion hw 10 1 Работа\ngrade s1 hw nope\ngrade s1 hw 11\ngrade s1 hw 8\ntotal s1 final\nexit\n")
	if err := console(&out).Run(input); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"неизвестная команда", "не является числом", "балл вне диапазона", "Анна Иванова | 8.00 / 10"} {
		if !strings.Contains(out.String(), expected) {
			t.Errorf("в выводе нет %q", expected)
		}
	}
}

func TestCommandsRejectMissingArguments(t *testing.T) {
	var out bytes.Buffer
	app := console(&out)
	for _, command := range []string{"student", "criterion a 10", "grade s1 hw", "cancel", "grades", "total s1", "results", "export final", "students extra", "criteria extra"} {
		if err := app.Execute(command); err == nil {
			t.Errorf("команда %q принята без нужных аргументов", command)
		}
	}
}

func TestDemoExportsFinalResults(t *testing.T) {
	var out bytes.Buffer
	path := filepath.Join(t.TempDir(), "results with spaces.csv")
	if err := console(&out).Demo(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil || len(records) != 3 {
		t.Fatalf("неверная выгрузка: %v, %v", records, err)
	}
	if records[1][2] != "8.40" || records[2][2] != "7.40" {
		t.Fatalf("неверные результаты демонстрации: %v", records)
	}
	if strings.Count(out.String(), "Отклонено:") != 6 {
		t.Fatal("демонстрация не показала ожидаемые отказы")
	}
}
