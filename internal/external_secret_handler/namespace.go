package external_secret_handler

import (
	"context"

	"github.com/berrybytes/01cloud-external-secret/internal/models"
	"github.com/sirupsen/logrus"
	apiv1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func CreateNamespace(clientSet kubernetes.Interface, input models.ExternalSecretRequest) error {
	// Namespaces are cluster-scoped, so metadata.namespace must stay empty.
	nsSpec := &apiv1.Namespace{ObjectMeta: metav1.ObjectMeta{
		Name:        input.Namespace,
		Annotations: input.Annotations,
		Labels:      input.Labels,
	}}
	_, err := clientSet.CoreV1().Namespaces().Get(context.TODO(), input.Namespace, metav1.GetOptions{})
	if err != nil {
		_, err := clientSet.CoreV1().Namespaces().Create(context.TODO(), nsSpec, metav1.CreateOptions{})
		if err != nil {
			logrus.Error("unable to create namespace :: ", err)
			return err
		}
	}
	return nil
}
