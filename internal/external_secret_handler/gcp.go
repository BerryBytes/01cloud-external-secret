package external_secret_handler

import (
	"context"
	"errors"
	"os"

	"github.com/berrybytes/01cloud-external-secret/helper/constants"
	"github.com/berrybytes/01cloud-external-secret/helper/external_secret_helper"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type GcpExternalSecret struct {
	Esc *ExternalSecretController
}

func NewGcpExternalSecret(esc *ExternalSecretController) *GcpExternalSecret {
	return &GcpExternalSecret{
		Esc: esc,
	}
}

func (ges *GcpExternalSecret) CreateCredSecret() error {
	secretReq := ges.Esc.ExternalSecretReq
	client := ges.Esc.DClient
	credSecretName := "cred-secret-" + secretReq.Namespace
	err := CreateNamespace(ges.Esc.ClientSet, secretReq)
	if err != nil {
		return err
	}
	gcpCred, err := os.ReadFile(secretReq.GcpCredential.ServiceAccount)
	if err != nil {
		// Do not wrap err: if the field holds inline key material instead of a path,
		// the OS error would echo it into logs and status messages.
		return errors.New("unable to read GCP service account file")
	}
	stringData := map[string]interface{}{
		"secret-access-credentials": string(gcpCred),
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
		ges.Esc.SendStatus(err.Error(), "Failed", false, constants.ExternalSecretStatus, constants.ERROR_CREATING_OR_FETCHING_RESOURCE)
		logrus.Error("error while creating cred secret :: ", err)
		return err
	}
	logrus.Info("successfully created cred secret")
	return nil
}

func (ges *GcpExternalSecret) CreateSecretStore() error {
	secretReq := ges.Esc.ExternalSecretReq
	client := ges.Esc.DClient
	secretStoreName := "secret-store-" + secretReq.Namespace
	secretStoreRes := schema.GroupVersionResource{Group: "external-secrets.io", Version: "v1beta1", Resource: "secretstores"}
	storeManifest := map[string]interface{}{
		"gcpsm": map[string]interface{}{
			"auth": map[string]interface{}{
				"secretRef": map[string]interface{}{
					"secretAccessKeySecretRef": map[string]interface{}{
						"name": "cred-secret-" + secretReq.Namespace,
						"key":  "secret-access-credentials",
					},
				},
			},
			"projectID": secretReq.GcpCredential.ProjectId,
		},
	}
	secretStore := external_secret_helper.SecretStoreCrd(secretReq.Namespace, storeManifest)
	logrus.Info("Creating secret store ...")
	_, err := client.Resource(secretStoreRes).Namespace(secretReq.Namespace).Get(context.TODO(), secretStoreName, metav1.GetOptions{})
	if err == nil {
		_ = client.Resource(secretStoreRes).Namespace(secretReq.Namespace).Delete(context.TODO(), secretStoreName, metav1.DeleteOptions{})
	}
	_, err = client.Resource(secretStoreRes).Namespace(secretReq.Namespace).Create(context.TODO(), secretStore, metav1.CreateOptions{})
	if err != nil {
		ges.Esc.SendStatus(err.Error(), "Failed", false, constants.ExternalSecretStatus, constants.ERROR_CREATING_OR_FETCHING_RESOURCE)
		logrus.Error("error while creating secret store :: ", err)
		return err
	}
	logrus.Info("successfully created secret store")
	return nil
}
