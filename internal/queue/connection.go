package queue

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

func Connect(amqpURL string) (*amqp.Connection, error) {
	return amqp.Dial(amqpURL)
}
