package main

import (
	"database/sql"
	"errors"
	"math"
)

const schema = `
CREATE TABLE IF NOT EXISTS accounts (
	user_id TEXT PRIMARY KEY,
	balance INTEGER NOT NULL DEFAULT 0 CHECK(balance >= 0)
);
CREATE TABLE IF NOT EXISTS inbox (
	order_id TEXT PRIMARY KEY
);`

type store struct {
	db *sql.DB
}

type account struct {
	UserID  string `json:"user_id"`
	Balance int64  `json:"balance"`
}

var errOverflow = errors.New("превышен максимальный баланс")

func (s store) create(userID string) (account, error) {
	a := account{UserID: userID}
	err := s.db.QueryRow(`INSERT INTO accounts(user_id) VALUES (?)
		ON CONFLICT(user_id) DO NOTHING RETURNING balance`, userID).Scan(&a.Balance)
	return a, err
}

func (s store) topUp(userID string, amount int64) (account, error) {
	a := account{UserID: userID}
	err := s.db.QueryRow(`UPDATE accounts SET balance = balance + ?
		WHERE user_id = ? AND balance <= ? RETURNING balance`,
		amount, userID, math.MaxInt64-amount).Scan(&a.Balance)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := s.balance(userID); err != nil {
			return account{}, err
		}
		return account{}, errOverflow
	}
	return a, err
}

func (s store) balance(userID string) (account, error) {
	a := account{UserID: userID}
	err := s.db.QueryRow("SELECT balance FROM accounts WHERE user_id = ?", userID).Scan(&a.Balance)
	return a, err
}
