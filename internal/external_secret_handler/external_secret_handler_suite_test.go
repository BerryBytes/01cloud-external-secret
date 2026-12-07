package external_secret_handler_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestExternalSecretHandler(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "ExternalSecretHandler Suite")
}
