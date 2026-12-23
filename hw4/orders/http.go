package main

import (
	"net/http"

	"github.com/1chous/kpo/hw4/internal/api"
)

func (s store) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", s.createOrder)
	mux.HandleFunc("GET /orders", s.listOrders)
	mux.HandleFunc("GET /orders/{id}", s.orderStatus)
	return mux
}

func (s store) createOrder(w http.ResponseWriter, r *http.Request) {
	userID := api.UserID(w, r)
	var input struct {
		Amount      int64  `json:"amount"`
		Description string `json:"description"`
	}
	if userID == "" || !api.Read(w, r, &input) {
		return
	}
	if input.Amount <= 0 {
		http.Error(w, "сумма должна быть положительной", http.StatusBadRequest)
		return
	}
	o, err := s.create(userID, input.Amount, input.Description)
	api.Reply(w, http.StatusCreated, o, err)
}

func (s store) listOrders(w http.ResponseWriter, r *http.Request) {
	userID := api.UserID(w, r)
	if userID == "" {
		return
	}
	orders, err := s.list(userID)
	api.Reply(w, http.StatusOK, orders, err)
}

func (s store) orderStatus(w http.ResponseWriter, r *http.Request) {
	userID := api.UserID(w, r)
	if userID == "" {
		return
	}
	status, err := s.status(userID, r.PathValue("id"))
	api.Reply(w, http.StatusOK, map[string]string{"status": status}, err)
}
