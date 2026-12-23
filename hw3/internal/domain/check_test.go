package domain_test

import (
	"github.com/1chous/kpo/hw3/internal/domain"
	"testing"
)

func TestCheckFileSize(t *testing.T) {
	for _, tc := range []struct {
		name    string
		data    []byte
		success bool
	}{
		{"empty", nil, false}, {"nonempty", []byte("source"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := domain.Check(domain.Submission{ID: "id", AssignmentID: "hw3"}, tc.data)
			if r.Success != tc.success || (r.Status == "passed") != tc.success || r.SubmissionID != "id" || r.CheckedAt.IsZero() || len(r.Details) == 0 {
				t.Fatalf("%+v", r)
			}
		})
	}
}

func TestUploadValidation(t *testing.T) {
	for _, tc := range []struct {
		student, assignment, filename string
		size                          int
	}{
		{"", "hw3", "file", 1}, {"s1", "../hw3", "file", 1},
		{"s1", "hw3", "../file", 1}, {"s1", "hw3", "file", domain.MaxFileSize + 1},
	} {
		if err := domain.ValidateUpload(tc.student, tc.assignment, tc.filename, tc.size); err == nil {
			t.Fatalf("принят неверный ввод %+v", tc)
		}
	}
	if err := domain.ValidateUpload("s1", "hw3", "file", 0); err != nil {
		t.Fatal(err)
	}
}
