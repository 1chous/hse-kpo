package main

import (
	"log"
	"net/http"

	"github.com/1chous/kpo/hw4/internal/queue"
)

func main() {
	db, err := queue.OpenDB("payments.db", schema)
	if err != nil {
		log.Fatal(err)
	}
	s := store{db}
	go queue.Run(db, queue.Requests, queue.Results, s.pay)
	log.Fatal(http.ListenAndServe(":8080", s.routes()))
}
