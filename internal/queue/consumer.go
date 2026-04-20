package queue

import (
	"context"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	ch      *amqp.Channel
	queue   string
	closing chan struct{}
}

func NewConsumer(conn *amqp.Connection, queueName string) (*Consumer, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("amqp channel: %w", err)
	}

	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		ch.Close()
		return nil, fmt.Errorf("amqp queue declare: %w", err)
	}
	return &Consumer{ch: ch, queue: queueName, closing: make(chan struct{})}, nil
}

func (c *Consumer) Consume(ctx context.Context) (<-chan amqp.Delivery, error) {
	deliveries, err := c.ch.Consume(c.queue, "", false, false, false, false, nil)
	if err != nil {
		return nil, fmt.Errorf("consume: %w", err)
	}

	out := make(chan amqp.Delivery)

	go func() {
		defer close(out)

		for {
			select {
			case <-ctx.Done():
				log.Println("context done")
				return

			case <-c.closing:
				return

			case delivery, ok := <-deliveries:
				if !ok {
					log.Println("deliveries channel closed")
					return
				}

				select {
				case out <- delivery:

				case <-ctx.Done():

					_ = delivery.Nack(false, true)
					return
				}
			}

		}
	}()
	return out, nil
}

func (c *Consumer) Close() error {
	close(c.closing)
	return c.ch.Close()
}
