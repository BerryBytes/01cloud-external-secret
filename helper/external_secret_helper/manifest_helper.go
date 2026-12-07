package external_secret_helper

import (
	"strings"

	"github.com/berrybytes/01cloud-external-secret/internal/models"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func SecretStoreCrd(ns string, storeManifest map[string]interface{}) *unstructured.Unstructured {
	secretStore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "external-secrets.io/v1beta1",
			"kind":       "SecretStore",
			"metadata": map[string]interface{}{
				"name": "secret-store-" + ns,
			},
			"spec": map[string]interface{}{
				"provider": storeManifest,
			},
		},
	}
	return secretStore
}

func CredSecretCrd(ns string, stringData map[string]interface{}) *unstructured.Unstructured {
	secret := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"stringData": stringData,
			"kind":       "Secret",
			"type":       "Opaque",
			"metadata": map[string]interface{}{
				"name":      "cred-secret-" + ns,
				"namespace": ns,
			},
		},
	}
	return secret
}

func ExternalSecretCrd(secretReq models.ExternalSecretRequest) *unstructured.Unstructured {
	if secretReq.AdditionalSetting.RefreshInterval == "" {
		secretReq.AdditionalSetting.RefreshInterval = "0"
	}
	if secretReq.AdditionalSetting.CreationPolicy == "" {
		secretReq.AdditionalSetting.CreationPolicy = "Owner"
	}
	if secretReq.AdditionalSetting.DeletionPolicy == "" {
		secretReq.AdditionalSetting.DeletionPolicy = "Retain"
	}
	data, dataFrom := SelectDataorDataFrom(secretReq)
	externalSecret := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "external-secrets.io/v1beta1",
			"kind":       "ExternalSecret",
			"metadata": map[string]interface{}{
				"name":      "external-secret-" + secretReq.Namespace,
				"namespace": secretReq.Namespace,
			},
			"spec": map[string]interface{}{
				"data":            data,
				"dataFrom":        dataFrom,
				"refreshInterval": secretReq.AdditionalSetting.RefreshInterval,
				"secretStoreRef": map[string]interface{}{
					"kind": "SecretStore",
					"name": "secret-store-" + secretReq.Namespace,
				},
				"target": map[string]interface{}{
					"creationPolicy": secretReq.AdditionalSetting.CreationPolicy,
					"deletionPolicy": secretReq.AdditionalSetting.DeletionPolicy,
					"name":           "secret-" + secretReq.Namespace,
				},
			},
		},
	}
	return externalSecret
}

func SelectDataorDataFrom(secretReq models.ExternalSecretRequest) ([]map[string]interface{}, []map[string]interface{}) {
	var mp []map[string]interface{}
	var dataMp []map[string]interface{}
	if secretReq.SecretName != "" {
		secretReq.Secrets = map[string]string{
			secretReq.SecretName: secretReq.Keys,
		}
	}
	for key, value := range secretReq.Secrets {
		if value == "" {
			dataMp = append(dataMp, map[string]interface{}{
				"extract": map[string]interface{}{
					"conversionStrategy": "Default",
					"decodingStrategy":   "None",
					"key":                key,
				},
			})
			continue
		}
		secretKeys := strings.Split(value, ",")
		for _, property := range secretKeys {
			mp = append(mp, map[string]interface{}{
				"secretKey": property,
				"remoteRef": map[string]interface{}{
					"key":      key,
					"property": property,
				},
			})
		}
	}
	return mp, dataMp
}
