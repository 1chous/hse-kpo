package main

import (
	"encoding/json/v2"

	"github.com/1chous/kpo/hw4/internal/queue"
)

func (s store) applyResult(body []byte) error {
	var result queue.Result
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}
	status := "CANCELLED"
	if result.Paid {
		status = "FINISHED"
	}
	_, err := s.db.Exec("UPDATE orders SET status = ? WHERE id = ? AND status = 'NEW'", status, result.OrderID)
	return err
}
