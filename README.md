# 01cloud-external-secret

[![CI](https://github.com/BerryBytes/01cloud-external-secret/actions/workflows/ci.yml/badge.svg)](https://github.com/BerryBytes/01cloud-external-secret/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.27-00ADD8.svg)](go.mod)

`01cloud-external-secret` is the 01cloud microservice that connects application environments to external secret managers:
**AWS Secrets Manager**, **GCP Secret Manager** and **HashiCorp Vault**.

It listens for requests on a message broker (Google Cloud Pub/Sub or RabbitMQ). For each request it creates the
[External Secrets Operator](https://external-secrets.io/) (ESO) resources a Kubernetes namespace needs, then reports
progress back to 01cloud.

## How it works

```
 01cloud API ──publish──▶  Pub/Sub / RabbitMQ  ──▶  01cloud-external-secret
                                                       │
                       ┌───────────────────────────────┼──────────────────────────────┐
                       ▼                               ▼                              ▼
          Kubernetes (target cluster)       websocket (API_SERVER)          event store (01cloud-store)
          • Namespace                       live status to the UI            Firestore or MongoDB
          • credentials Secret
          • SecretStore (aws | gcp | vault)
          • ExternalSecret ──▶ ESO syncs the secret
```

The service subscribes to these topics. With Pub/Sub, each name is prefixed by `GCLOUD_NAMESPACE-`.

| Topic                         | Direction | Purpose                                                        |
| ----------------------------- | --------- | -------------------------------------------------------------- |
| `external-secret`             | in        | Create or update the SecretStore and ExternalSecret for an environment |
| `external-secret-sync`        | in        | Re-sync an existing ExternalSecret                             |
| `external-secret-status`      | out       | Result of a create or update request                           |
| `external-secret-sync-status` | out       | Result of a sync request                                       |

Error codes returned in status messages:

| Code | Meaning                                  |
| ---- | ---------------------------------------- |
| 1001 | External Secrets Operator not found      |
| 1002 | Invalid credentials                      |
| 1003 | Invalid secret name or keys              |
| 1004 | Template keys not found in the secret    |
| 1005 | Error creating or fetching a resource    |

See [docs/features-and-limitations.md](docs/features-and-limitations.md) for features and known limitations.

## Requirements

- Go 1.27+ (to build from source)
- A Kubernetes cluster with the [External Secrets Operator](https://external-secrets.io/) installed. The service
  creates `external-secrets.io/v1beta1` resources, so use an ESO release that still serves `v1beta1`.
- Google Cloud Pub/Sub **or** RabbitMQ
- Firestore **or** MongoDB for the event store ([01cloud-store](https://github.com/BerryBytes/01cloud-store))

## Configuration

Configuration is read from environment variables. A `.env` file in the working directory is also loaded; see
[`.env.sample`](.env.sample).

| Variable           | Required        | Description                                                        |
| ------------------ | --------------- | ------------------------------------------------------------------ |
| `MESSAGE_TYPE`     | no              | `pubsub` (default) or `rabbitmq`                                   |
| `GCLOUD_PROJECT`   | pubsub/firestore | Google Cloud project ID                                           |
| `GCLOUD_NAMESPACE` | pubsub          | Prefix for topic and subscription names                            |
| `RABBITMQ_URL`     | rabbitmq        | AMQP URL; use `amqps://` in production                             |
| `API_SERVER`       | yes             | Base URL of the 01cloud websocket server, e.g. `wss://api.example.com` |
| `API_SECRET`       | yes             | Token used to authenticate to the websocket server                 |
| `STORE_TYPE`       | no              | `firestore` (default) or `mongo`                                   |
| `MONGO_URL`        | mongo           | MongoDB connection string                                          |
| `MONGO_DB`         | mongo           | MongoDB database name                                              |

Google Cloud clients use [Application Default Credentials](https://cloud.google.com/docs/authentication/application-default-credentials),
for example `GOOGLE_APPLICATION_CREDENTIALS` or Workload Identity.

## Quick start

```bash
cp .env.sample .env        # fill in your values
make build                 # builds bin/external-secret
./bin/external-secret
```

With Docker:

```bash
make docker                # builds 01cloud-external-secret:dev
docker run --env-file .env 01cloud-external-secret:dev
```

The image is based on `gcr.io/distroless/static` and runs as a non-root user.

## Development

```bash
make test    # unit tests with the race detector
make lint    # golangci-lint
make vuln    # govulncheck
```

Larger features follow spec-driven development with [GitHub Spec Kit](https://github.com/github/spec-kit). See
[CONTRIBUTING.md](CONTRIBUTING.md#spec-driven-development-spec-kit) and the project
[constitution](.specify/memory/constitution.md).

## Security

This service handles cloud credentials. Read the [security model](SECURITY.md#security-model-and-trust-boundaries)
before deploying it, and report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) and the [Code of Conduct](CODE_OF_CONDUCT.md).

## License

Licensed under the [Apache License 2.0](LICENSE).
