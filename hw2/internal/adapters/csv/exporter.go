package csv

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/1chous/kpo/hw2/internal/application"
)

type Exporter struct{}

func (Exporter) Export(path string, results []application.Result) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("создание CSV: %w", err)
	}
	records := make([][]string, 0, len(results)+1)
	records = append(records, []string{"student_id", "name", "total", "graded", "criteria", "mode"})
	for _, result := range results {
		records = append(records, []string{
			result.StudentID,
			result.Name,
			strconv.FormatFloat(result.Total, 'f', 2, 64),
			strconv.Itoa(result.Graded),
			strconv.Itoa(result.Criteria),
			string(result.Mode),
		})
	}
	writer := csv.NewWriter(file)
	writeErr := writer.WriteAll(records)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("запись CSV: %w", err)
	}
	return nil
}
