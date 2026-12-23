package main

import (
	"testing"

	"github.com/1chous/kpo/hw4/internal/queue"
)

func TestOrderAndResult(t *testing.T) {
	db, err := queue.OpenDB(":memory:", schema)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := store{db}
	o, err := s.create("u", 100, "book")
	if err != nil {
		t.Fatal(err)
	}
	var body string
	err = db.QueryRow("SELECT body FROM outbox WHERE order_id = ?", o.ID).Scan(&body)
	if err != nil || body == "" || o.Status != "NEW" {
		t.Fatalf("order = %+v, body = %s, err = %v", o, body, err)
	}
	for _, paid := range []string{"true", "true", "false"} {
		result := `{"order_id":"` + o.ID + `","paid":` + paid + `}`
		if err := s.applyResult([]byte(result)); err != nil {
			t.Fatal(err)
		}
		status, err := s.status("u", o.ID)
		if err != nil || status != "FINISHED" {
			t.Fatalf("status = %s, err = %v", status, err)
		}
	}
}
