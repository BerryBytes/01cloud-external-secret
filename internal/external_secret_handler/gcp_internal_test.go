package external_secret_handler

import (
	"strings"
	"testing"

	"github.com/berrybytes/01cloud-external-secret/internal/models"
)

// If a caller passes inline key material instead of a file path, the returned error
// must not echo it (Constitution, Principle I).
func TestGcpCreateCredSecretDoesNotLeakInlineKey(t *testing.T) {
	const keyMaterial = `{"type":"service_account","private_key":"-----BEGIN PRIVATE KEY-----MIIEsecretdata"}`
	repo, err := NewFakeRepo(&models.ExternalSecretRequest{
		Provider:      "gcp",
		Namespace:     "demo",
		GcpCredential: models.GcpCredential{ProjectId: "p", ServiceAccount: keyMaterial},
	})
	if err != nil {
		t.Fatal(err)
	}

	err = repo.Provider().CreateCredSecret()
	if err == nil {
		t.Fatal("expected an error for a non-existent service account file")
	}
	// Make sure we failed at the file read, not earlier, so the leak check is meaningful.
	if err.Error() != "unable to read GCP service account file" {
		t.Fatalf("unexpected error (did the test reach ReadFile?): %v", err)
	}
	for _, s := range []string{"PRIVATE KEY", "MIIEsecretdata", "service_account"} {
		if strings.Contains(err.Error(), s) {
			t.Fatalf("error leaks key material (%q): %v", s, err)
		}
	}
}
