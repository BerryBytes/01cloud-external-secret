package external_secret_handler

import (
	"context"

	"github.com/berrybytes/01cloud-external-secret/helper/constants"
	"github.com/berrybytes/01cloud-external-secret/helper/external_secret_helper"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type AwsExternalSecret struct {
	Esc *ExternalSecretController
}

func NewAwsExternalSecret(esc *ExternalSecretController) *AwsExternalSecret {
	return &AwsExternalSecret{
		Esc: esc,
	}
}

func (aes *AwsExternalSecret) CreateCredSecret() error {
	secretReq := aes.Esc.ExternalSecretReq
	client := aes.Esc.DClient
	credSecretName := "cred-secret-" + secretReq.Namespace
	err := CreateNamespace(aes.Esc.ClientSet, secretReq)
	if err != nil {
		return err
	}
	stringData := map[string]interface{}{
		"access-key":        secretReq.AwsCredential.AccessKey,
		"secret-access-key": secretReq.AwsCredential.SecretKey,
	}
	Secret := schema.GroupVersionResource{Group: "", Version: "v1", Resource: "secrets"}
	secret := external_secret_helper.CredSecretCrd(secretReq.Namespace, stringData)
	logrus.Info("creating cred secret ...")
	_, err = client.Resource(Secret).Namespace(secretReq.Namespace).Get(context.TODO(), credSecretName, metav1.GetOptions{})
	if err == nil {
		_ = client.Resource(Secret).Namespace(secretReq.Namespace).Delete(context.TODO(), credSecretName, metav1.DeleteOptions{})
	}
	_, err = client.Resource(Secret).Namespace(secretReq.Namespace).Create(context.TODO(), secret, metav1.CreateOptions{})
	if err != nil {
		aes.Esc.SendStatus(err.Error(), "Failed", false, constants.ExternalSecretStatus, constants.ERROR_CREATING_OR_FETCHING_RESOURCE)
		logrus.Error("error while creating cred secret :: ", err)
		return err
	}
	logrus.Info("successfully created cred secret")
	return nil
}

func (aes *AwsExternalSecret) CreateSecretStore() error {
	secretReq := aes.Esc.ExternalSecretReq
	client := aes.Esc.DClient
	secretStoreName := "secret-store-" + secretReq.Namespace
	storeManifest := map[string]interface{}{
		"aws": map[string]interface{}{
			"auth": map[string]interface{}{
				"secretRef": map[string]interface{}{
					"accessKeyIDSecretRef": map[string]interface{}{
						"key":  "access-key",
						"name": "cred-secret-" + secretReq.Namespace,
					},
					"secretAccessKeySecretRef": map[string]interface{}{
						"key":  "secret-access-key",
						"name": "cred-secret-" + secretReq.Namespace,
					},
				},
			},
			"region":  secretReq.AwsCredential.Region,
			"service": "SecretsManager",
		},
	}
	secretStoreRes := schema.GroupVersionResource{Group: "external-secrets.io", Version: "v1beta1", Resource: "secretstores"}
	secretStore := external_secret_helper.SecretStoreCrd(secretReq.Namespace, storeManifest)
	logrus.Info("Creating secret store ...")
	_, err := client.Resource(secretStoreRes).Namespace(secretReq.Namespace).Get(context.TODO(), secretStoreName, metav1.GetOptions{})
	if err == nil {
		_ = client.Resource(secretStoreRes).Namespace(secretReq.Namespace).Delete(context.TODO(), secretStoreName, metav1.DeleteOptions{})
	}
	_, err = client.Resource(secretStoreRes).Namespace(secretReq.Namespace).Create(context.TODO(), secretStore, metav1.CreateOptions{})
	if err != nil {
		aes.Esc.SendStatus(err.Error(), "Failed", false, constants.ExternalSecretStatus, constants.ERROR_CREATING_OR_FETCHING_RESOURCE)
		logrus.Error("error while creating secret store :: ", err)
		return err
	}
	logrus.Info("successfully created secret store")
	return nil
}
