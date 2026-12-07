// Package websocket provides the methods to emit the logs and status in the websocket
package websocket

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"github.com/berrybytes/01cloud-external-secret/internal/connection"
	smodel "github.com/berrybytes/01cloud-store/model"
	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
	apiv1 "k8s.io/api/core/v1"
)

type Interface interface {
	EmitLogs(id uint, resp string, step smodel.LogSteps, name string)
	EmitWatcher(id uint, resp map[string]interface{}, name string, logSteps []smodel.LogSteps)
	EmitEvents(id uint, event *apiv1.Event)
	WriteMessage(id uint, data []byte)
	Destroy()
}

// New initialise the WsController with Websocket connection as wsConn and mutex for preventing race condition
// return WsController
func New(id uint) *WsController {
	return &WsController{
		wsConn: connection.WebsocketConn(id),
		mutex:  &sync.Mutex{},
	}

}

func testConnection() *websocket.Conn {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()

	// Convert http://127.0.0.1 to ws://127.0.0.
	u := "ws" + strings.TrimPrefix(s.URL, "http")

	// Connect to the server
	ws, resp, _ := websocket.DefaultDialer.Dial(u, nil)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	return ws
}

func NewMock() *WsController {
	return &WsController{
		wsConn: testConnection(),
		mutex:  &sync.Mutex{},
	}
}

// Destroy for closing the Websocket connection
func (controller *WsController) Destroy() {
	connection.CloseWebsocketConn(controller.wsConn)
}

// EmitLogs publishes the logs of realtime to websocket
// this method is specially for ci logs only . it will emit the logs as type ci-logs to ui which
// also includes the steps of workflow and name as well.
func (controller *WsController) EmitLogs(id uint, resp string, step smodel.LogSteps, name string) {
	controller.WriteMessage(id, []byte{})
}

// EmitWatcher publishes the building job status to websocket
// It is specific for Watch event as type ci-watcher
// func (controller *WsController) EmitWatcher(id uint, resp map[string]interface{}, name string, logSteps []smodel.LogSteps) {
// 	controller.WriteMessage(id, []byte{})
// }

func (controller *WsController) EmitWatcher(id uint, resp map[string]interface{}, name string) {
	mp := &map[string]interface{}{
		"type": "external-secret-watcher",
		"data": resp,
		"name": name,
	}
	data, err := json.Marshal(mp)
	if err != nil {
		log.Error(err)
		return
	}
	controller.WriteMessage(id, data)
	log.Debug("status-sent")
}

// EmitEvents emits the logs related to activity ie. success or failure etc.
// It is of type activity-logs
func (controller *WsController) EmitEvents(id uint, event *apiv1.Event) {
	convertedData, err := ConvertDataToMap(event)
	if err != nil {
		log.Error("error converting interface to map ", err)
		return
	}
	mp := &map[string]interface{}{
		"type":      "activity-logs",
		"data":      convertedData,
		"namespace": event.Namespace,
	}
	data, err := json.Marshal(mp)
	if err != nil {
		log.Error(err)
		return
	}
	controller.WriteMessage(id, data)
	log.Debug("status-sent")
}

// WriteMessage writes the message body to the established websocket connection.
// mutex is also used to prevent race condition while writing message.
func (controller *WsController) WriteMessage(id uint, data []byte) {
	if controller.mutex != nil {
		controller.mutex.Lock()
		defer controller.mutex.Unlock()
	}
	if controller.wsConn == nil {
		//controller.reEstablishConnection(id, data)
		return
	}
	err := controller.wsConn.WriteMessage(websocket.BinaryMessage, data)
	if err != nil {
		controller.reEstablishConnection(id, data)
		return
	}
}

// reEstablishConnection is responsible for reconnection of websocket if the connection is broken in middle of sending message.
func (controller *WsController) reEstablishConnection(id uint, data []byte) {
	controller.wsConn = connection.WebsocketConn(id)
	err := controller.wsConn.WriteMessage(websocket.BinaryMessage, data)
	if err != nil {
		log.Error(err)
	}
}

func ConvertDataToMap(data interface{}) (map[string]interface{}, error) {
	var res map[string]interface{}
	dataByte, _ := json.Marshal(data)
	if err := json.Unmarshal(dataByte, &res); err != nil {
		return nil, errors.New("can't convert interface{} to map")
	}
	return res, nil
}
