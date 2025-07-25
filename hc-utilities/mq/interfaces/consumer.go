package interfaces

type IEventSubscriber interface {
	Subscribe(queueName string, handler func([]byte)) error
}
