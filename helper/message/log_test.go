package message

import (
	"bytes"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
)

func TestLogReceivedOmitsPayload(t *testing.T) {
	var buf bytes.Buffer
	prev := log.StandardLogger().Out
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	body := []byte(`{"aws_credential":{"access_key":"AKIAEXAMPLE","secret_key":"topsecret"},"vault_credential":{"token":"hvs.vaulttoken"}}`)
	logReceived("external-secret", body)

	out := buf.String()
	for _, secret := range []string{"AKIAEXAMPLE", "topsecret", "hvs.vaulttoken"} {
		if strings.Contains(out, secret) {
			t.Fatalf("log line leaked %q: %s", secret, out)
		}
	}
	if !strings.Contains(out, "external-secret") {
		t.Fatalf("log line should name the queue: %s", out)
	}
}
