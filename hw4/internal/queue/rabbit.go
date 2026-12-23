package queue

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func Run(db *sql.DB, incoming, outgoing string, handle func([]byte) error) {
	for {
		err := exchange(db, incoming, outgoing, handle)
		log.Printf("RabbitMQ: %v, повтор через 2 секунды", err)
		time.Sleep(2 * time.Second)
	}
}

func exchange(db *sql.DB, incoming, outgoing string, handle func([]byte) error) error {
	conn, err := amqp.Dial(os.Getenv("AMQP_URL"))
	if err != nil {
		return err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	for _, name := range []string{incoming, outgoing} {
		if _, err := ch.QueueDeclare(name, true, false, false, false, nil); err != nil {
			return err
		}
	}
	if err := ch.Confirm(false); err != nil {
		return err
	}
	returned := ch.NotifyReturn(make(chan amqp.Return, 1))
	if err := ch.Qos(1, 0, false); err != nil {
		return err
	}
	deliveries, err := ch.Consume(incoming, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case msg, ok := <-deliveries:
			if !ok {
				return errors.New("очередь закрыта")
			}
			if err := handle(msg.Body); err != nil {
				return err
			}
			if err := msg.Ack(false); err != nil {
				return err
			}
		case <-tick.C:
			for range 20 {
				err := publish(db, ch, outgoing, returned)
				if errors.Is(err, sql.ErrNoRows) {
					break
				}
				if err != nil {
					return err
				}
			}
		}
	}
}

func publish(db *sql.DB, ch *amqp.Channel, name string, returned <-chan amqp.Return) error {
	var id string
	var body []byte
	err := db.QueryRow("SELECT order_id, body FROM outbox ORDER BY rowid LIMIT 1").Scan(&id, &body)
	if err != nil {
		return err
	}
	confirm, err := ch.PublishWithDeferredConfirm("", name, true, false, amqp.Publishing{
		MessageId:    id,
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		Body:         body,
	})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ok, err := confirm.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("брокер не подтвердил публикацию")
	}
	select {
	case <-returned:
		return errors.New("сообщение не попало в очередь")
	default:
		_, err = db.Exec("DELETE FROM outbox WHERE order_id = ?", id)
		return err
	}
}
