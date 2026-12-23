package main

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/1chous/kpo/hw4/internal/api"
)

func (s store) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", s.createAccount)
	mux.HandleFunc("POST /accounts/top-up", s.topUpAccount)
	mux.HandleFunc("GET /accounts/balance", s.getBalance)
	return mux
}

func (s store) createAccount(w http.ResponseWriter, r *http.Request) {
	userID := api.UserID(w, r)
	if userID == "" {
		return
	}
	a, err := s.create(userID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "счёт уже существует", http.StatusConflict)
		return
	}
	api.Reply(w, http.StatusCreated, a, err)
}

func (s store) topUpAccount(w http.ResponseWriter, r *http.Request) {
	userID := api.UserID(w, r)
	var input struct {
		Amount int64 `json:"amount"`
	}
	if userID == "" || !api.Read(w, r, &input) {
		return
	}
	if input.Amount <= 0 {
		http.Error(w, "сумма должна быть положительной", http.StatusBadRequest)
		return
	}
	a, err := s.topUp(userID, input.Amount)
	if errors.Is(err, errOverflow) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	api.Reply(w, http.StatusOK, a, err)
}

func (s store) getBalance(w http.ResponseWriter, r *http.Request) {
	userID := api.UserID(w, r)
	if userID == "" {
		return
	}
	a, err := s.balance(userID)
	api.Reply(w, http.StatusOK, a, err)
}
