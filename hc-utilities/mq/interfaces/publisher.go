package interfaces

// IEventPublisher defines a generic interface for publishing events/messages to queues.
type IEventPublisher interface {
	Publish(queueName string, message []byte) error
}
