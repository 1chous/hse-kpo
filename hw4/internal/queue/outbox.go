package queue

import (
	"database/sql"
	"encoding/json/v2"

	_ "github.com/mattn/go-sqlite3"
)

func OpenDB(path, schema string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(schema + `
		CREATE TABLE IF NOT EXISTS outbox (
			order_id TEXT PRIMARY KEY,
			body BLOB NOT NULL
		);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Enqueue(tx *sql.Tx, orderID string, message any) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO outbox(order_id, body) VALUES (?, ?)", orderID, body)
	return err
}
