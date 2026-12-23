package api

import (
	"database/sql"
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
	"strings"
)

func UserID(w http.ResponseWriter, r *http.Request) string {
	id := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if id == "" {
		http.Error(w, "нужен user_id", http.StatusBadRequest)
	}
	return id
}

func Read(w http.ResponseWriter, r *http.Request, input any) bool {
	err := json.UnmarshalRead(http.MaxBytesReader(w, r.Body, 1<<20), input, json.RejectUnknownMembers(true))
	if err != nil {
		http.Error(w, "некорректный JSON", http.StatusBadRequest)
	}
	return err == nil
}

func Reply(w http.ResponseWriter, status int, data any, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "не найдено", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Print(err)
		http.Error(w, "ошибка базы данных", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.MarshalWrite(w, data); err != nil {
		log.Print(err)
	}
}
