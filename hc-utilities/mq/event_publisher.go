package mq

import (
	"fmt"
	"hc-utilities/mq/interfaces"
	"log"

	"github.com/streadway/amqp"
)

// EventPublisher implements IEventPublisher interface
type EventPublisher struct {
	channel *RabbitMQ
}

// NewEventPublisher creates a new EventPublisher
func NewEventPublisher() interfaces.IEventPublisher {
	return &EventPublisher{
		channel: GetRabbitMQInstance(),
	}
}

// Publish sends a message to the given queue
func (p *EventPublisher) Publish(queueName string, message []byte) error {
	ch := p.channel.GetChannel()

	_, err := ch.QueueDeclare(
		queueName,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		nil,   // args
	)
	if err != nil {
		return fmt.Errorf("queue declare failed: %w", err)
	}

	err = ch.Publish(
		"",        // exchange
		queueName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        message,
		},
	)
	if err != nil {
		log.Printf("🐰 Failed to publish message: %v", err)
		return fmt.Errorf("message publish failed: %w", err)
	}

	log.Printf("📤 Message published to queue %s", queueName)
	return nil
}
