package websocket

import (
	"sync"

	"github.com/gorilla/websocket"
)

type WsController struct {
	wsConn *websocket.Conn
	mutex  *sync.Mutex
}
