package queue

import (
	"context"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	ch      *amqp.Channel
	queue   string
	closing chan struct{}
}

func NewProducer(conn *amqp.Connection, queueName string) (*Producer, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("amqp channel: %w", err)
	}

	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		ch.Close()
		return nil, fmt.Errorf("queue declare: %w", err)
	}

	return &Producer{ch: ch, queue: queueName, closing: make(chan struct{})}, nil

}

func (p *Producer) PublishOrderID(ctx context.Context, orderID int64) error {
	body := []byte(fmt.Sprintf("%d", orderID))
	err := p.ch.PublishWithContext(ctx, "", p.queue, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "text/plain",
		Body:         body,
	})
	if err != nil {

		return fmt.Errorf("publish: %w", err)
	}

	log.Printf("queue: published order_id=%d", orderID)

	return nil
}

func (p *Producer) Close() error {
	close(p.closing)
	return p.ch.Close()
}
