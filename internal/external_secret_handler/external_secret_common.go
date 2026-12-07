package external_secret_handler

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/berrybytes/01cloud-external-secret/helper"
	"github.com/berrybytes/01cloud-external-secret/helper/constants"
	"github.com/berrybytes/01cloud-external-secret/helper/external_secret_helper"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type CommonExternalSecret struct {
	Esc *ExternalSecretController
}

func NewCommonExternalSecret(esc *ExternalSecretController) *CommonExternalSecret {
	return &CommonExternalSecret{
		Esc: esc,
	}
}

func (aes *CommonExternalSecret) CheckExternalSecretOperatorStatus() error {
	client := aes.Esc.DClient
	exResource := schema.GroupVersionResource{Group: "external-secrets.io", Version: "v1beta1", Resource: "externalsecrets"}
	_, err := client.Resource(exResource).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		logrus.Error(err)
		aes.Esc.SendStatus("external secret resource not found, please install external secret operator and retry", "Failed", false, constants.ExternalSecretStatus, constants.ERROR_OPERATOR_NOT_FOUND)
		return err
	}
	return nil
}

func (aes *CommonExternalSecret) CreateExternalSecret() error {
	secretReq := aes.Esc.ExternalSecretReq
	client := aes.Esc.DClient
	dest := "external-secret-" + secretReq.Namespace
	externalSecretRes := schema.GroupVersionResource{Group: "external-secrets.io", Version: "v1beta1", Resource: "externalsecrets"}
	externalSecret := external_secret_helper.ExternalSecretCrd(secretReq)
	logrus.Info("creating external secret ...")
	_, err := client.Resource(externalSecretRes).Namespace(secretReq.Namespace).Get(context.TODO(), dest, metav1.GetOptions{})
	if err == nil {
		_ = client.Resource(externalSecretRes).Namespace(secretReq.Namespace).Delete(context.TODO(), dest, metav1.DeleteOptions{})
	}
	var externalUnstructed *unstructured.Unstructured
	b, _ := json.Marshal(externalSecret)
	err = json.Unmarshal(b, &externalUnstructed)
	if err != nil {
		logrus.Error("external unstructed unmarshall error :: ", err)
	}
	_, err = client.Resource(externalSecretRes).Namespace(secretReq.Namespace).Create(context.TODO(), externalUnstructed, metav1.CreateOptions{})
	if err != nil {
		logrus.Error("error while creating external secret :: ", err)
		return err
	}
	time.Sleep(5 * time.Second)
	err = EventWatcher(aes.Esc, constants.ExternalSecretStatus)
	if err != nil {
		logrus.Error("error from external secret event :: ", err)
		return err
	}
	logrus.Info("successfully created external secret")
	return nil
}

func (aes *CommonExternalSecret) GetSecrets() error {
	secretReq := aes.Esc.ExternalSecretReq
	client := aes.Esc.ClientSet
	result, err := client.CoreV1().Secrets(secretReq.Namespace).Get(context.TODO(), "secret-"+secretReq.Namespace, metav1.GetOptions{})
	if err != nil {
		logrus.Error(err)
		//Send to websocket and send to store
		aes.Esc.SendStatus("error while fetching newly created secret", "Failed", false, constants.ExternalSecretStatus, constants.ERROR_CREATING_OR_FETCHING_RESOURCE)
		return err
	}
	datas := result.Data
	secretKeys := make([]string, 0, len(datas))
	for k := range datas {
		secretKeys = append(secretKeys, k)
	}
	err = helper.ServiceTypeCheck(secretReq.EnvironmentType, secretKeys, secretReq.PluginUrl)
	if err != nil {
		logrus.Error("error while validating secret keys :: ", err)
		aes.Esc.SendStatus(err.Error(), "Failed", false, constants.ExternalSecretStatus, constants.ERROR_TEMPLATE_KEYS_NOT_FOUND)
		return err
	}
	aes.Esc.SendStatus("secrets fetched", "Success", true, constants.ExternalSecretStatus, 0)
	return nil
}

func EventWatcher(aes *ExternalSecretController, statusType string) error {
	input := aes.ExternalSecretReq
	externalSecretRes := schema.GroupVersionResource{Group: "external-secrets.io", Version: "v1beta1", Resource: "externalsecrets"}
	esecret, err := aes.DClient.Resource(externalSecretRes).Namespace(input.Namespace).Get(context.TODO(), "external-secret-"+input.Namespace, metav1.GetOptions{})
	if err != nil {
		logrus.Error("unable to get external secret ::", err)
		return err
	}
	uid := esecret.GetUID()
	result, err := aes.ClientSet.CoreV1().Events(input.Namespace).List(context.TODO(), metav1.ListOptions{FieldSelector: "involvedObject.uid=" + string(uid), TypeMeta: metav1.TypeMeta{Kind: "ExternalSecret"}})
	if err != nil {
		logrus.Error("error in event watcher :: ", err)
		return err
	}
	for _, event := range result.Items {
		logrus.Info("Message :: " + event.Message + ", Reason :: " + event.Reason)
		if event.Reason != "Updated" {
			aes.SendStatus(event.Message, event.Reason, false, statusType, constants.ERROR_INVALID_CREDENTIALS)
			return errors.New(event.Message)
		}
	}
	return nil
}

func (aes *CommonExternalSecret) UpdateExternalSecret() error {
	secretReq := aes.Esc.ExternalSecretReq
	client := aes.Esc.DClient
	dest := "external-secret-" + secretReq.Namespace
	externalSecretRes := schema.GroupVersionResource{Group: "external-secrets.io", Version: "v1beta1", Resource: "externalsecrets"}
	logrus.Info("updating external secret ...")
	result, err := client.Resource(externalSecretRes).Namespace(secretReq.Namespace).Get(context.TODO(), dest, metav1.GetOptions{})
	if err != nil {
		return err
	}
	result.Object["metadata"] = map[string]interface{}{
		"name":            result.GetName(),
		"namespace":       result.GetNamespace(),
		"resourceVersion": result.GetResourceVersion(),
		"annotations": map[string]interface{}{
			"force-sync": strconv.FormatInt(time.Now().Unix(), 10),
		},
	}
	_, err = client.Resource(externalSecretRes).Namespace(secretReq.Namespace).Update(context.TODO(), result, metav1.UpdateOptions{})
	if err != nil {
		logrus.Error("error while updating external secret :: ", err)
		return err
	}
	time.Sleep(5 * time.Second)
	err = EventWatcher(aes.Esc, constants.ExternalSecretSyncStatus)
	if err != nil {
		logrus.Error("error from external secret event :: ", err)
		return err
	}
	aes.Esc.SendStatus("secrets synced", "Success", true, constants.ExternalSecretSyncStatus, 0)
	logrus.Info("successfully synced external secret")
	return nil
}
