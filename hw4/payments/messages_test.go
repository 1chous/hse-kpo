package main

import (
	"sync"
	"testing"

	"github.com/1chous/kpo/hw4/internal/queue"
)

func TestConcurrentPayments(t *testing.T) {
	db, err := queue.OpenDB(":memory:", schema)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := store{db}
	if _, err := s.create("u"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.topUp("u", 100); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if _, err := s.topUp("u", 1); err != nil {
				t.Error(err)
			}
		})
		for _, id := range []string{"a", "b"} {
			wg.Go(func() {
				body := `{"user_id":"u","amount":70,"order_id":"` + id + `"}`
				if err := s.pay([]byte(body)); err != nil {
					t.Error(err)
				}
			})
		}
	}
	wg.Wait()

	a, err := s.balance("u")
	if err != nil || a.Balance != 40 {
		t.Fatalf("balance = %d, want 40, err = %v", a.Balance, err)
	}
	var total, paid int
	err = db.QueryRow(`SELECT count(*), sum(json_extract(CAST(body AS TEXT), '$.paid')) FROM outbox`).Scan(&total, &paid)
	if err != nil || total != 2 || paid != 1 {
		t.Fatalf("total = %d, paid = %d, err = %v", total, paid, err)
	}
}

func TestPaymentRollbackAndRedelivery(t *testing.T) {
	db, err := queue.OpenDB(":memory:", schema)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := store{db}
	_, err = db.Exec(`INSERT INTO accounts VALUES ('u', 100);
		INSERT INTO outbox VALUES ('a', 'busy');`)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"order_id":"a","user_id":"u","amount":25}`)
	if err := s.pay(body); err == nil {
		t.Fatal("expected outbox conflict")
	}
	for attempt, want := range []int64{100, 75, 75} {
		if attempt > 0 {
			if _, err := db.Exec("DELETE FROM outbox"); err != nil {
				t.Fatal(err)
			}
			if err := s.pay(body); err != nil {
				t.Fatal(err)
			}
		}
		a, err := s.balance("u")
		if err != nil || a.Balance != want {
			t.Fatalf("balance = %d, want %d, err = %v", a.Balance, want, err)
		}
	}
}
