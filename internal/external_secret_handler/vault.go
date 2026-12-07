package external_secret_handler

import (
	"context"

	"github.com/berrybytes/01cloud-external-secret/helper/constants"
	"github.com/berrybytes/01cloud-external-secret/helper/external_secret_helper"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type VaultExternalSecret struct {
	Esc *ExternalSecretController
}

func NewVaultExternalSecret(esc *ExternalSecretController) *VaultExternalSecret {
	return &VaultExternalSecret{
		Esc: esc,
	}
}

func (ves *VaultExternalSecret) CreateCredSecret() error {
	secretReq := ves.Esc.ExternalSecretReq
	client := ves.Esc.DClient
	credSecretName := "cred-secret-" + secretReq.Namespace
	err := CreateNamespace(ves.Esc.ClientSet, secretReq)
	if err != nil {
		return err
	}
	stringData := map[string]interface{}{
		"token": secretReq.VaultCredential.Token,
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
		ves.Esc.SendStatus(err.Error(), "Failed", false, constants.ExternalSecretStatus, constants.ERROR_CREATING_OR_FETCHING_RESOURCE)
		logrus.Error("error while creating cred secret :: ", err)
		return err
	}
	logrus.Info("successfully created cred secret")
	return nil
}

func (ves *VaultExternalSecret) CreateSecretStore() error {
	secretReq := ves.Esc.ExternalSecretReq
	client := ves.Esc.DClient
	secretStoreName := "secret-store-" + secretReq.Namespace
	secretStoreRes := schema.GroupVersionResource{Group: "external-secrets.io", Version: "v1beta1", Resource: "secretstores"}
	if secretReq.VaultCredential.Version == "" {
		secretReq.VaultCredential.Version = "v2"
	}
	storeManifest := map[string]interface{}{
		"vault": map[string]interface{}{
			"server":  secretReq.VaultCredential.Server,
			"path":    secretReq.VaultCredential.Path,
			"version": secretReq.VaultCredential.Version,
			"auth": map[string]interface{}{
				"tokenSecretRef": map[string]interface{}{
					"key":  "token",
					"name": "cred-secret-" + secretReq.Namespace,
				},
			},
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
		ves.Esc.SendStatus(err.Error(), "Failed", false, constants.ExternalSecretStatus, constants.ERROR_CREATING_OR_FETCHING_RESOURCE)
		logrus.Error("error while creating secret store :: ", err)
		return err
	}
	logrus.Info("successfully created secret store")
	return nil
}
