package main

import (
	"log"
	"net/http"

	"github.com/1chous/kpo/hw4/internal/queue"
)

func main() {
	db, err := queue.OpenDB("orders.db", schema)
	if err != nil {
		log.Fatal(err)
	}
	s := store{db}
	go queue.Run(db, queue.Results, queue.Requests, s.applyResult)
	log.Fatal(http.ListenAndServe(":8080", s.routes()))
}
