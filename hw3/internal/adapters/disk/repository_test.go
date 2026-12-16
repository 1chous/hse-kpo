package disk_test

import (
	"bytes"
	"errors"
	"sync"
	"testing"

	"github.com/1chous/kpo/hw3/internal/adapters/disk"
	"github.com/1chous/kpo/hw3/internal/application"
	"github.com/1chous/kpo/hw3/internal/domain"
)

func TestArtifactsSurviveReopenAndDoNotOverwrite(t *testing.T) {
	root := t.TempDir()
	repository, err := disk.NewArtifacts(root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := application.NewStore(repository).Upload("s1", "hw3", "main.go", []byte("original"))
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Save(s, []byte("replacement")); err == nil {
		t.Fatal("артефакт перезаписан")
	}
	reopened, err := disk.NewArtifacts(root)
	if err != nil {
		t.Fatal(err)
	}
	actual, data, err := reopened.Get(s.ID)
	if err != nil || actual != s || !bytes.Equal(data, []byte("original")) {
		t.Fatalf("%+v %s %v", actual, data, err)
	}
	list, err := reopened.List("hw3")
	if err != nil || len(list) != 1 {
		t.Fatalf("%v %v", list, err)
	}
	list, err = reopened.List("other")
	if err != nil || len(list) != 0 {
		t.Fatalf("%v %v", list, err)
	}
	if _, _, err := reopened.Get("unknown"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	if _, _, err := reopened.Get("../outside"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatal(err)
	}
}

func TestReportsAtomicReplacementAndReopen(t *testing.T) {
	root := t.TempDir()
	r, err := disk.NewReports(root)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			report := domain.Report{SubmissionID: "id", AssignmentID: "hw3", Success: i%2 == 0, Details: []string{"complete"}}
			if err := r.Save(report); err != nil {
				t.Error(err)
			}
			actual, err := r.Get("id")
			if err != nil || len(actual.Details) != 1 {
				t.Errorf("%+v %v", actual, err)
			}
		})
	}
	wg.Wait()
	r, err = disk.NewReports(root)
	if err != nil {
		t.Fatal(err)
	}
	list, err := r.List("hw3")
	if err != nil || len(list) != 1 {
		t.Fatalf("%v %v", list, err)
	}
	if _, err := r.Get("unknown"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
}
