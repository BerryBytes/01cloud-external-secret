package external_secret_handler

import (
	"strings"
	"sync"
	"time"

	"github.com/berrybytes/01cloud-external-secret/internal/models"
	"github.com/sirupsen/logrus"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// storeMu serialises asynchronous event writes; store implementations are not required to be
// safe for concurrent use.
var storeMu sync.Mutex

func (esController *ExternalSecretController) SendStatus(msg string, status string, success bool, topic string, errorCode int) {
	typ := "Normal"
	if !success {
		typ = "Error"
	}
	event := GetEvents(esController.ExternalSecretReq.Namespace, msg, typ, status)
	var secret []string
	for key := range esController.ExternalSecretReq.Secrets {
		secret = append(secret, key)
	}
	secretKey := strings.Join(secret, ",")
	err := esController.MessageBroker.Publish(topic, models.ExternalSecretResponse{
		EnvironmentId: esController.ExternalSecretReq.EnvironmentId,
		SecretName:    secretKey,
		Namespace:     esController.ExternalSecretReq.Namespace,
		StatusMessage: event.Message,
		Reason:        status,
		Success:       success,
		ErrorCode:     errorCode,
	})
	if err != nil {
		logrus.Error("error while publishing :: ", err)
	}
	err = esController.MessageBroker.Publish("error-queue", models.ErrorMessage{
		EnvironmentId: int(esController.ExternalSecretReq.EnvironmentId),
		Code:          errorCode,
		Message:       msg,
		Source:        "external-secret",
		Time:          time.Now(),
	})
	if err != nil {
		logrus.Error("error while publishing error-queue msg :: ", err)
	}
	esController.WsConn.EmitEvents(esController.ExternalSecretReq.EnvironmentId, event)
	go func() {
		storeMu.Lock()
		defer storeMu.Unlock()
		err := esController.StoreClient.Event().StoreEventData(event)
		if err != nil {
			logrus.Error(err)
		}
	}()
}

func GetEvents(ns, msg, typ, reason string) *v1.Event {
	event := v1.Event{
		ObjectMeta: metav1.ObjectMeta{
			CreationTimestamp: metav1.Now(),
			Name:              "external-secret-" + ns,
			Namespace:         ns,
		},
		InvolvedObject: v1.ObjectReference{
			Kind:      "ExternalSecret",
			Namespace: ns,
			Name:      "external-secret-" + ns,
		},
		Message: msg,
		Type:    typ,
		Reason:  reason,
	}
	return &event
}
