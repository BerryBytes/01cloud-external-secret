package message

import (
	"os"
)

type Queue struct{}

func NewQueue() QueueInterface {
	return &Queue{}
}

type QueueInterface interface {
	GetQueue() QueueDefInterface
	GetFakeQueue() QueueDefInterface
}

type QueueDefInterface interface {
	Subscribe(topicName string, function func(interface{}) error)
	Publish(topic string, req interface{}) error
}

func isPubsub() bool {
	return os.Getenv("MESSAGE_TYPE") == "" || os.Getenv("MESSAGE_TYPE") == "pubsub"
}
func isRabbitmq() bool {
	return os.Getenv("MESSAGE_TYPE") == "rabbitmq"
}

func (c *Queue) GetQueue() QueueDefInterface {
	if isPubsub() {
		return NewPubsubRoutine()
	}
	if isRabbitmq() {
		return NewRabbitmqRoutine()
	}
	return nil
}

func (c *Queue) GetFakeQueue() QueueDefInterface {
	return NewFakeRoutine()
}
