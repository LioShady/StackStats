package consume

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"StackStats/services/enricher/internal/topic"

	amqp "github.com/rabbitmq/amqp091-go"
)

const queueName = "semantic.samples"

type Message struct {
	ID       int64  `json:"id"`
	Tag      string `json:"tag"`
	Text     string `json:"text"`
	Year     int32  `json:"year"`
	Accepted bool   `json:"accepted"`
}

type Labeler interface {
	Label(context.Context, string) (topic.Fields, error)
}

type Store interface {
	HasLabel(context.Context, int64) (bool, error)
	SaveLabel(context.Context, Message, topic.Fields) error
}

func Run(ctx context.Context, log *slog.Logger, url string, labeler Labeler, store Store) error {
	conn, err := amqp.Dial(url)
	if err != nil {
		return err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	if _, err := ch.QueueDeclare(queueName, true, false, false, false, nil); err != nil {
		return err
	}
	if err := ch.Qos(1, 0, false); err != nil {
		return err
	}
	msgs, err := ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	log.Info("enricher waiting")
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-msgs:
			if !ok {
				return fmt.Errorf("sample queue closed")
			}
			err := handle(ctx, labeler, store, msg.Body)
			ack, requeue := topic.Disposition(err, msg.Redelivered)
			if err != nil {
				log.Warn("label failed", "redelivered", msg.Redelivered, "err", err)
			}
			if ack {
				if err := msg.Ack(false); err != nil {
					return err
				}
				continue
			}
			if err := msg.Nack(false, requeue); err != nil {
				return err
			}
		}
	}
}

func handle(ctx context.Context, labeler Labeler, store Store, body []byte) error {
	var msg Message
	if err := json.Unmarshal(body, &msg); err != nil {
		return err
	}
	if msg.ID <= 0 || msg.Text == "" {
		return fmt.Errorf("invalid sample")
	}
	seen, err := store.HasLabel(ctx, msg.ID)
	if err != nil {
		return err
	}
	if seen {
		return nil
	}
	label, err := labeler.Label(ctx, msg.Text)
	if err != nil {
		return err
	}
	return store.SaveLabel(ctx, msg, label)
}
