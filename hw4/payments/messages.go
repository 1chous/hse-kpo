package main

import (
	"encoding/json/v2"
	"errors"

	"github.com/1chous/kpo/hw4/internal/queue"
)

func (s store) pay(body []byte) error {
	var req queue.Request
	if err := json.Unmarshal(body, &req); err != nil {
		return err
	}
	if req.OrderID == "" || req.UserID == "" || req.Amount <= 0 {
		return errors.New("некорректный запрос оплаты")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	insert, err := tx.Exec("INSERT INTO inbox(order_id) VALUES (?) ON CONFLICT DO NOTHING", req.OrderID)
	if err != nil {
		return err
	}
	count, err := insert.RowsAffected()
	if err != nil || count == 0 {
		return err
	}

	debit, err := tx.Exec(`UPDATE accounts SET balance = balance - ?
		WHERE user_id = ? AND balance >= ?`, req.Amount, req.UserID, req.Amount)
	if err != nil {
		return err
	}
	count, err = debit.RowsAffected()
	if err != nil {
		return err
	}
	result := queue.Result{OrderID: req.OrderID, Paid: count == 1}
	if err := queue.Enqueue(tx, req.OrderID, result); err != nil {
		return err
	}
	return tx.Commit()
}
