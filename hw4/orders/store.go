package main

import (
	"database/sql"
	"uuid"

	"github.com/1chous/kpo/hw4/internal/queue"
)

const schema = `
CREATE TABLE IF NOT EXISTS orders (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL,
	amount INTEGER NOT NULL CHECK(amount > 0),
	description TEXT NOT NULL,
	status TEXT NOT NULL
);`

type store struct {
	db *sql.DB
}

type order struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s store) create(userID string, amount int64, description string) (order, error) {
	o := order{uuid.New().String(), userID, amount, description, "NEW"}
	tx, err := s.db.Begin()
	if err != nil {
		return order{}, err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`INSERT INTO orders(id, user_id, amount, description, status)
		VALUES (?, ?, ?, ?, ?)`, o.ID, o.UserID, o.Amount, o.Description, o.Status)
	if err != nil {
		return order{}, err
	}
	req := queue.Request{OrderID: o.ID, UserID: userID, Amount: amount}
	if err := queue.Enqueue(tx, o.ID, req); err != nil {
		return order{}, err
	}
	return o, tx.Commit()
}

func (s store) list(userID string) ([]order, error) {
	rows, err := s.db.Query(`SELECT id, user_id, amount, description, status
		FROM orders WHERE user_id = ? ORDER BY rowid DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var orders []order
	for rows.Next() {
		var o order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Amount, &o.Description, &o.Status); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (s store) status(userID, id string) (string, error) {
	var status string
	err := s.db.QueryRow("SELECT status FROM orders WHERE user_id = ? AND id = ?", userID, id).Scan(&status)
	return status, err
}
