package mq

import (
	"fmt"
	"hc-utilities/mq/interfaces"
	"log"
	//"github.com/streadway/amqp"
)

type EventSubscriber struct {
	channel *RabbitMQ
}

// Constructor
func NewEventSubscriber() interfaces.IEventSubscriber {
	return &EventSubscriber{
		channel: GetRabbitMQInstance(),
	}
}

// Implementation
func (s *EventSubscriber) Subscribe(queueName string, handler func([]byte)) error {
	ch := s.channel.GetChannel()

	_, err := ch.QueueDeclare(
		queueName,
		true, false, false, false, nil,
	)
	if err != nil {
		return fmt.Errorf("queue declare failed: %w", err)
	}

	msgs, err := ch.Consume(
		queueName, "", true, false, false, false, nil,
	)
	if err != nil {
		return fmt.Errorf("queue consume failed: %w", err)
	}

	go func() {
		for msg := range msgs {
			log.Printf("📥 Received message from queue %s: %s", queueName, msg.Body)
			handler(msg.Body)
		}
	}()

	return nil
}
