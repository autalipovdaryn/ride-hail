package publisher

import (
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeNameDriverTopic = "driver_topic"
)

type publisherDriverTopic struct {
	ch *amqp.Channel
	mu sync.Mutex
}

func New(conn *amqp.Connection) (*publisherDriverTopic, error) {
	const op = "publisher.New"
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	p := publisherDriverTopic{ch: ch}

	if err = p.DeclareTopology(ch); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &p, nil
}

func (p *publisherDriverTopic) PublishDriverTopic(routingKey string, body []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	const op = "publisher.Publish"
	if err := p.ch.Publish(
		ExchangeNameDriverTopic,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (p *publisherDriverTopic) DeclareTopology(ch *amqp.Channel) error {
	err := ch.ExchangeDeclare(
		ExchangeNameDriverTopic,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	return nil
}
