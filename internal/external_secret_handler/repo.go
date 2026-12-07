package external_secret_handler

import (
	"github.com/sirupsen/logrus"
)

type ExternalSecretCollectionInterface interface {
	Provider() ProviderInterface
	Common() CommonInterface
}

func (r *Repo) Provider() ProviderInterface {
	if r == nil {
		logrus.Error("repo is nil")
		return nil
	}
	if r.Esc.ExternalSecretReq.Provider == "aws" {
		return NewAwsExternalSecret(r.Esc)
	}
	if r.Esc.ExternalSecretReq.Provider == "vault" {
		return NewVaultExternalSecret(r.Esc)
	}
	if r.Esc.ExternalSecretReq.Provider == "gcp" {
		return NewGcpExternalSecret(r.Esc)
	}
	return nil
}

func (r *Repo) Common() CommonInterface {
	if r == nil {
		logrus.Error("repo is nil")
		return nil
	}
	return NewCommonExternalSecret(r.Esc)
}

type CommonInterface interface {
	CheckExternalSecretOperatorStatus() error
	CreateExternalSecret() error
	GetSecrets() error
	UpdateExternalSecret() error
}

type ProviderInterface interface {
	CreateCredSecret() error
	CreateSecretStore() error
}
