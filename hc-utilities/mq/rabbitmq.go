package mq

import (
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/streadway/amqp"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

var instance *RabbitMQ
var once sync.Once

// GetRabbitMQInstance returns a singleton RabbitMQ connection
func GetRabbitMQInstance() *RabbitMQ {
	once.Do(func() {
		instance = &RabbitMQ{}
		err := instance.connect()
		if err != nil {
			log.Fatalf("Failed to connect to RabbitMQ: %v", err)
		}
	})
	return instance
}

func (r *RabbitMQ) connect() error {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		url = "amqp://guest:guest@localhost:5672/"
	}

	conn, err := amqp.Dial(url)
	if err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("channel creation failed: %w", err)
	}

	r.conn = conn
	r.channel = ch
	return nil
}

// GetChannel provides the RabbitMQ channel
func (r *RabbitMQ) GetChannel() *amqp.Channel {
	return r.channel
}
