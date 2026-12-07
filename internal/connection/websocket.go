// Package connection
package connection

import (
	"fmt"
	neturl "net/url"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
)

// WebsocketConn creates websocket connection with the server url provide at env API_SERVER.
// websocket by default connect with ws-server with room= env-{{environment id}}.
// It returns the connection object and any mutex ( mutex is for preventing race condition while writing to websocket).
func WebsocketConn(envId uint) *websocket.Conn {
	url := websocketURL(os.Getenv("API_SERVER"), envId, os.Getenv("API_SECRET"))
	log.Infof("connecting to %s", RedactToken(url))
	var c *websocket.Conn
	var err error
	// Output: Retry for 3 times if failed
	for i := 1; i <= 3; i++ {
		c, _, err = websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			if i == 3 {
				log.Fatalf("Error in Websocket connection: %s", redactSecret(err.Error(), os.Getenv("API_SECRET")))
			}
			log.Infof("Retrying Websocket connection = %v", i)
			time.Sleep(3 * time.Second)
		} else {
			break
		}
	}
	log.Info("WebSocket Opened")
	return c
}

// websocketURL builds the ws-server URL for the environment room.
func websocketURL(server string, envId uint, token string) string {
	return server + "/ws-server?room=env-" + fmt.Sprintf("%d", envId) + "&token=" + neturl.QueryEscape(token)
}

// RedactToken replaces the value of the token query parameter so the URL can be logged safely.
func RedactToken(rawURL string) string {
	u, err := neturl.Parse(rawURL)
	if err != nil {
		return "<unparseable url>"
	}
	q := u.Query()
	if q.Has("token") {
		q.Set("token", "REDACTED")
		u.RawQuery = q.Encode()
	}
	return u.String()
}

// redactSecret removes a secret (raw or query-escaped) from a message, e.g. a dial error that echoes the URL.
func redactSecret(msg, secret string) string {
	if secret == "" {
		return msg
	}
	msg = strings.ReplaceAll(msg, neturl.QueryEscape(secret), "REDACTED")
	return strings.ReplaceAll(msg, secret, "REDACTED")
}

// CloseWebsocketConn closes the websocket connection
func CloseWebsocketConn(conn *websocket.Conn) {
	err := conn.Close()
	if err != nil {
		log.Error(err)
		return
	}
	log.Info("Websocket Connection Closed")
}
