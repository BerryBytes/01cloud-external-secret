package message

import log "github.com/sirupsen/logrus"

// logReceived records that a message arrived without logging its payload.
// Payloads carry provider credentials (AWS keys, Vault tokens, ...) and must never reach the logs.
func logReceived(name string, body []byte) {
	log.Infof("Got message on %s (%d bytes)", name, len(body))
}
