package connection

import (
	"strings"
	"testing"
)

func TestRedactTokenRemovesSecret(t *testing.T) {
	const secret = "s3cr3t-t0ken&with=specials"
	url := websocketURL("wss://api.example.com", 42, secret)

	redacted := RedactToken(url)

	if strings.Contains(redacted, "s3cr3t") {
		t.Fatalf("redacted URL still contains the token: %s", redacted)
	}
	if !strings.Contains(redacted, "token=REDACTED") {
		t.Fatalf("redacted URL should mark the token as REDACTED: %s", redacted)
	}
	if !strings.Contains(redacted, "room=env-42") {
		t.Fatalf("redacted URL should keep the room parameter: %s", redacted)
	}
}

func TestWebsocketURLEscapesToken(t *testing.T) {
	url := websocketURL("ws://localhost:8080", 7, "a&b=c")
	if !strings.HasSuffix(url, "&token=a%26b%3Dc") {
		t.Fatal("token was not query-escaped")
	}
}

func TestRedactTokenWithoutToken(t *testing.T) {
	in := "ws://localhost:8080/ws-server?room=env-1"
	if got := RedactToken(in); got != in {
		t.Fatalf("URL without token should be unchanged, got %s", got)
	}
}

func TestRedactSecretInDialError(t *testing.T) {
	secret := "tok+en/=="
	url := websocketURL("ws://bad host", 1, secret)
	msg := redactSecret(`parse "`+url+`": invalid character " " in host name`, secret)
	if strings.Contains(msg, "tok+en") || strings.Contains(msg, "tok%2Ben") {
		t.Fatalf("dial error still contains the token: %s", msg)
	}
	if !strings.Contains(msg, "token=REDACTED") {
		t.Fatalf("dial error should mark the token as REDACTED: %s", msg)
	}
}
