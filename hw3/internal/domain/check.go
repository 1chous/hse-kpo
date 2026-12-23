package domain

import "time"

func Check(s Submission, data []byte) Report {
	r := Report{SubmissionID: s.ID, AssignmentID: s.AssignmentID, Status: "failed", CheckedAt: time.Now().UTC(), Details: []string{"Файл пуст."}}
	if len(data) > 0 {
		r.Status = "passed"
		r.Success = true
		r.Details = []string{"Файл непустой. Проверка размера пройдена."}
	}
	return r
}
