package main

import (
	"github.com/berrybytes/01cloud-external-secret/helper/constants"
	message_helper "github.com/berrybytes/01cloud-external-secret/helper/message"
	"github.com/berrybytes/01cloud-external-secret/internal/external_secret_handler"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	// A .env file is optional: in containers configuration comes from the environment.
	if err := godotenv.Load(); err != nil {
		logrus.Info("no .env file loaded, using process environment")
	}
	logrus.Info("external secret service is running...")
	messageBroker := message_helper.NewQueue().GetQueue()
	// creating a channel to start listening from pub/sub with multiple topics and also start api server
	ch := make(chan bool)
	functionList := map[string]func(interface{}) error{
		constants.ExternalSecret:     external_secret_handler.ExternalSecretProcess,
		constants.ExternalSecretSync: external_secret_handler.ExternalSecretSync,
	}

	for name, function := range functionList {
		go messageBroker.Subscribe(name, function)
	}
	<-ch
}
