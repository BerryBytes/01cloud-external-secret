package external_secret_handler_test

import (
	. "github.com/berrybytes/01cloud-external-secret/internal/external_secret_handler"
	"github.com/berrybytes/01cloud-external-secret/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ExternalSecretHandler", func() {
	Describe("aws external secret process", func() {
		externalReq := models.ExternalSecretRequest{
			Provider:  "aws",
			Namespace: "",
		}
		ex, _ := NewFakeRepo(&externalReq)
		Context("provider is aws", func() {
			It("should show error", func() {
				err := ExternalSecretProcessController(ex)
				Expect(err).To(HaveOccurred())
			})
		})
	})
	Describe("gcp external secret process", func() {
		externalReq := models.ExternalSecretRequest{
			Provider: "gcp",
		}
		ex, _ := NewFakeRepo(&externalReq)
		Context("provider is gcp", func() {
			It("should show error", func() {
				err := ExternalSecretProcessController(ex)
				Expect(err).To(HaveOccurred())
			})
		})
	})
	Describe("gcp external secret process", func() {
		externalReq := models.ExternalSecretRequest{
			Provider: "vault",
		}
		ex, _ := NewFakeRepo(&externalReq)
		Context("provider is vault", func() {
			It("should show error", func() {
				err := ExternalSecretProcessController(ex)
				Expect(err).To(HaveOccurred())
			})
		})
	})
	Describe("vault external secret sync", func() {
		externalReq := models.ExternalSecretRequest{
			Provider: "vault",
		}
		ex, _ := NewFakeRepo(&externalReq)
		Context("when provider is vault", func() {
			It("should show error", func() {
				err := ExternalSecretSyncController(ex)
				Expect(err).To(HaveOccurred())
			})
		})
	})
})
