package external_secret_handler

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/berrybytes/01cloud-external-secret/helper"
	"github.com/berrybytes/01cloud-external-secret/helper/message"
	ws "github.com/berrybytes/01cloud-external-secret/helper/websocket"
	"github.com/berrybytes/01cloud-external-secret/internal/models"
	store "github.com/berrybytes/01cloud-store"
	"github.com/sirupsen/logrus"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type ExternalSecretController struct {
	WsConn            *ws.WsController
	MessageBroker     message.QueueDefInterface
	StoreClient       store.StoreInterface
	ClientSet         kubernetes.Interface
	DClient           dynamic.Interface
	ExternalSecretReq models.ExternalSecretRequest
}

func (esController *ExternalSecretController) GetConfig(KubeConfigFile string) error {
	config, clientSet, err := esController.InitCluster(KubeConfigFile)
	if err != nil {
		return err
	}
	esController.ClientSet = clientSet
	client, _ := dynamic.NewForConfig(config)
	esController.DClient = client
	return nil
}

func (esController *ExternalSecretController) InitCluster(kubeConfigPath string) (*rest.Config, *kubernetes.Clientset, error) {
	if kubeConfigPath != "" {
		if _, err := os.Stat(kubeConfigPath); err != nil {
			return nil, nil, fmt.Errorf("cluster config not exits. %s", kubeConfigPath)
		}
	}
	config, err := clientcmd.BuildConfigFromFlags("", kubeConfigPath)
	if err != nil {
		return nil, nil, err
	}
	client, err := kubernetes.NewForConfig(config)
	return config, client, err
}

func ExternalSecretProcess(i interface{}) error {
	req := helper.GetExternalSecretRequest(i)
	if req == nil {
		return errors.New("external secret request is nil")
	}
	repo, err := NewRepo(req)
	if err != nil {
		return err
	}
	err = ExternalSecretProcessController(repo)
	if err != nil {
		return err
	}
	return nil
}

func ExternalSecretProcessController(repo ExternalSecretCollectionInterface) error {
	// err := repo.Common().CheckExternalSecretOperatorStatus()
	// if err != nil {
	// 	return err
	// }
	err := repo.Provider().CreateCredSecret()
	if err != nil {
		return err
	}
	err = repo.Provider().CreateSecretStore()
	if err != nil {
		return err
	}
	time.Sleep(3 * time.Second)
	err = repo.Common().CreateExternalSecret()
	if err != nil {
		return err
	}
	err = repo.Common().GetSecrets()
	if err != nil {
		return err
	}
	logrus.Info("Successfully synced secret")
	return nil
}

func ExternalSecretSync(i interface{}) error {
	req := helper.GetExternalSecretRequest(i)
	if req == nil {
		return errors.New("external secret request is nil")
	}
	repo, err := NewRepo(req)
	if err != nil {
		return err
	}
	err = ExternalSecretSyncController(repo)
	if err != nil {
		return err
	}
	return nil
}

func ExternalSecretSyncController(repo ExternalSecretCollectionInterface) error {
	err := repo.Common().UpdateExternalSecret()
	if err != nil {
		return err
	}
	return err
}
