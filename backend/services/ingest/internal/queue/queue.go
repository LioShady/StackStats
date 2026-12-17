package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"StackStats/services/ingest/internal/sample"

	amqp "github.com/rabbitmq/amqp091-go"
)

const Name = "semantic.samples"

type Message struct {
	ID       int64  `json:"id"`
	Tag      string `json:"tag"`
	Text     string `json:"text"`
	Year     int32  `json:"year"`
	Accepted bool   `json:"accepted"`
}

func Publish(ctx context.Context, url string, items []sample.Item) error {
	if url == "" {
		return fmt.Errorf("rabbit url is empty")
	}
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
	_, err = ch.QueueDeclare(Name, true, false, false, false, nil)
	if err != nil {
		return err
	}
	for _, item := range items {
		body, err := json.Marshal(Message{
			ID: item.ID, Tag: item.Tag, Text: item.Text, Year: item.Year, Accepted: item.Accepted,
		})
		if err != nil {
			return err
		}
		err = ch.PublishWithContext(ctx, "", Name, false, false, amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
