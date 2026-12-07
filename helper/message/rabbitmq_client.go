package message

import (
	"encoding/json"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
	log "github.com/sirupsen/logrus"
)

type RabbitmqRoutine struct {
	Client *amqp.Channel
}

func NewRabbitmqRoutine() *RabbitmqRoutine {
	conn, err := amqp.Dial(os.Getenv("RABBITMQ_URL"))
	if err != nil {
		log.Fatal("Failed to connect", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Failed to create channel", err)
	}
	return &RabbitmqRoutine{
		Client: ch,
	}
}

func (c *RabbitmqRoutine) Subscribe(name string, method func(interface{}) error) {
	_, err := c.Client.QueueDeclare(name, false, false, false, false, nil)
	if err != nil {
		log.Fatalf("queue not declared: %v", err)
	}
	msgs, err := c.Client.Consume(
		name, "", true, false, false, false, nil,
	)
	if err != nil {
		log.Fatal("Failed to consume", err)
	}
	for d := range msgs {
		logReceived(name, d.Body)
		err := method(d.Body)
		if err != nil {
			log.Error(err)
		}
	}
}

func (c *RabbitmqRoutine) Publish(name string, req interface{}) error {
	_, err := c.Client.QueueDeclare(name, false, false, false, false, nil)
	if err != nil {
		log.Fatalf("queue not declared: %v", err)
	}
	msg, err := json.Marshal(req)
	if err != nil {
		log.Error("Unable to convert model to json;")
		return err
	}
	err = c.Client.Publish(
		"", name, false, false,
		amqp.Publishing{Body: msg},
	)
	if err != nil {
		log.Error(err)
		return err
	}
	log.Infof("Published a message in queue %s", name)
	return nil
}
