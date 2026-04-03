package publisher

import (
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeNameLocationFanout = "location_fanout"
)

type publisherLocation struct {
	ch *amqp.Channel
	mu sync.Mutex
}

func NewLocationPublisher(conn *amqp.Connection) (*publisherLocation, error) {
	const op = "publisher.NewLocationPublisher"
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	p := publisherLocation{ch: ch}

	if err = p.declareTopology(ch); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &p, nil
}

func (p *publisherLocation) PublishLocationFanout(body []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	const op = "publisher.Publish"
	if err := p.ch.Publish(
		ExchangeNameLocationFanout,
		"",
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

func (p *publisherLocation) declareTopology(ch *amqp.Channel) error {
	err := ch.ExchangeDeclare(
		ExchangeNameLocationFanout,
		"fanout",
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
