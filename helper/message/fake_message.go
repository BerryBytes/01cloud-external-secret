package message

import (
	"cloud.google.com/go/pubsub/v2/pstest"
)

type FakeRoutine struct {
	Client *FakeClient
}

func NewFakeRoutine() *FakeRoutine {
	client := NewFakeClient()
	return &FakeRoutine{
		Client: client,
	}
}

type FakeClient struct {
	Client *pstest.Server
}

func NewFakeClient() *FakeClient {
	return &FakeClient{
		Client: pstest.NewServer(pstest.ServerReactorOption{}),
	}
}

func (d *FakeRoutine) Subscribe(topic string, method func(interface{}) error) {
}

func (d *FakeRoutine) Publish(topic string, req interface{}) error {
	newTopic := "projects/fakeproject/topics/" + topic
	d.Client.Client.Publish(newTopic, []byte{}, map[string]string{})
	return nil
}
