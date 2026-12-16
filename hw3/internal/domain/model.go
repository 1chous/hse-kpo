package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const MaxFileSize = 5 << 20

var (
	ErrNotFound = errors.New("объект не найден")
	ErrInvalid  = errors.New("некорректные данные")
	ErrTooLarge = errors.New("файл превышает 5 МиБ")
	identifier  = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

type Submission struct {
	ID           string    `json:"id"`
	StudentID    string    `json:"student_id"`
	AssignmentID string    `json:"assignment_id"`
	Filename     string    `json:"filename"`
	Size         int       `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
}

func ValidateID(id string) error {
	if !identifier.MatchString(id) {
		return fmt.Errorf("%w: идентификатор должен содержать 1–64 латинских буквы, цифры, '-' или '_'", ErrInvalid)
	}
	return nil
}

func ValidateUpload(student, assignment, filename string, size int) error {
	if err := ValidateID(student); err != nil {
		return err
	}
	if err := ValidateID(assignment); err != nil {
		return err
	}
	if strings.TrimSpace(filename) == "" || len(filename) > 255 || strings.ContainsAny(filename, "/\\\r\n") {
		return fmt.Errorf("%w: недопустимое имя файла", ErrInvalid)
	}
	if size > MaxFileSize {
		return ErrTooLarge
	}
	return nil
}

type Report struct {
	SubmissionID string    `json:"submission_id"`
	AssignmentID string    `json:"assignment_id"`
	Status       string    `json:"status"`
	Success      bool      `json:"success"`
	Details      []string  `json:"details"`
	CheckedAt    time.Time `json:"checked_at"`
}

type Artifact struct {
	Submission Submission `json:"submission"`
	Content    []byte     `json:"content"`
}

type Entry struct {
	Submission Submission `json:"submission"`
	Report     *Report    `json:"report"`
}

type Summary struct {
	AssignmentID string  `json:"assignment_id"`
	Total        int     `json:"total"`
	Passed       int     `json:"passed"`
	Failed       int     `json:"failed"`
	Pending      int     `json:"pending"`
	Entries      []Entry `json:"entries"`
}
