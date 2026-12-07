package external_secret_handler

import (
	"github.com/berrybytes/01cloud-external-secret/helper/message"
	ws "github.com/berrybytes/01cloud-external-secret/helper/websocket"
	"github.com/berrybytes/01cloud-external-secret/internal/models"
	store "github.com/berrybytes/01cloud-store"
	fakestore "github.com/berrybytes/01cloud-store/fake"
	"k8s.io/apimachinery/pkg/runtime"
	dfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"
)

type Repo struct {
	Esc *ExternalSecretController
}

func NewRepo(input *models.ExternalSecretRequest) (ExternalSecretCollectionInterface, error) {
	esc := &ExternalSecretController{
		WsConn:            ws.New(input.EnvironmentId),
		MessageBroker:     message.NewQueue().GetQueue(),
		StoreClient:       store.NewStore(),
		ExternalSecretReq: *input,
	}
	err := esc.GetConfig(input.KubeconfigPath)
	if err != nil {
		return nil, err
	}
	return &Repo{
		Esc: esc,
	}, nil
}

func NewFakeRepo(input *models.ExternalSecretRequest) (ExternalSecretCollectionInterface, error) {
	esc := &ExternalSecretController{
		WsConn:            ws.NewMock(),
		MessageBroker:     message.NewQueue().GetFakeQueue(),
		StoreClient:       fakestore.NewFakeStore(),
		ExternalSecretReq: *input,
		ClientSet:         fake.NewSimpleClientset(),
		DClient:           dfake.NewSimpleDynamicClient(runtime.NewScheme()),
	}
	return &Repo{
		Esc: esc,
	}, nil
}
