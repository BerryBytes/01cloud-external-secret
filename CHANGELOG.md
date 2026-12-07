# Changelog

All notable changes to this project are documented in this file.
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.7.0] - 2026-12-07

First open-source release.

### Security

- Stop logging raw Pub/Sub and RabbitMQ message bodies. They contain provider credentials (AWS keys, Vault tokens).
- Redact the API token in the logged websocket URL and in websocket dial errors. Query-escape the token in the URL.
- Return a generic error when the GCP service account file cannot be read, so inline key material is never echoed.
- Upgrade all dependencies; `govulncheck` reports no known vulnerabilities.
- Container image now runs as non-root on `distroless/static` and no longer needs SSH or private module access to build.

### Changed

- Go 1.27 (toolchain go1.27.4); previously Go 1.18.
- `cloud.google.com/go/pubsub` migrated to `cloud.google.com/go/pubsub/v2`.
- `github.com/streadway/amqp` (unmaintained) replaced by `github.com/rabbitmq/amqp091-go`.
- Kubernetes client libraries upgraded to v0.37. `k8s.io/client-go` v0.37 requires an untagged
  `github.com/gorilla/websocket` commit, and the Google Cloud libraries require an untagged `cloud.google.com/go/auth`
  commit, so both appear as pseudo-versions in `go.mod`.
- `github.com/berrybytes/01cloud-store` now uses the public v1.0.0 release.
- Test suite migrated from Ginkgo v1 to Ginkgo v2.
- A missing `.env` file is no longer fatal in `main`; configuration can come from the environment.
- The service fails fast with a clear error when `MESSAGE_TYPE=pubsub` and `GCLOUD_PROJECT` is empty.
- The websocket token is now query-escaped in the connection URL.
- Bump `google.golang.org/api` to v0.317.0 and `google.golang.org/grpc` to v1.85.0 (#1).

### Removed

- Internal deployment workflows. They are replaced by a public CI workflow (build, test, lint, govulncheck, Docker build).
- `github.com/labstack/echo` dependency.

## [1.6.54]

### Changed

- Added test cases for external secret processes.

## [1.6.53]

### Changed

- Handle error codes and messages according to the new implementation.

## [1.6.52]

### Changed

- Added an error code in event annotations when sending status.
- Send error codes over Pub/Sub; error codes are now integers.

### Fixed

- Pub/Sub message acknowledgement.

## [1.6.51]

### Added

- GCP Secret Manager provider.
- HashiCorp Vault provider (KV v2 by default).

### Fixed

- Added auth to the Vault SecretStore; report every key missing from a template environment.
- Reset schema keys to an empty list instead of nil.

## [1.6.50]

### Added

- Check that the External Secrets Operator is installed in the cluster.
- Support for multiple secrets and keys.
- Secret sync.

### Changed

- Status reporting and event emission over websocket; activity log events.

### Fixed

- Type and reason arguments when sending status.
- Name, namespace and creation timestamp in event object metadata.

[Unreleased]: https://github.com/BerryBytes/01cloud-external-secret/compare/v1.7.0...HEAD
[1.7.0]: https://github.com/BerryBytes/01cloud-external-secret/releases/tag/v1.7.0
