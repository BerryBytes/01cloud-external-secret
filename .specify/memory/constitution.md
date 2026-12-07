<!--
Sync Impact Report
- Version change: template → 1.0.0 (initial ratification)
- Principles added: I. Secrets Never Leak; II. Secure by Default; III. Test-Backed Changes;
  IV. Contract Stability; V. Simplicity and Operability
- Sections added: Technology and Dependency Policy; Development Workflow and Quality Gates; Governance
- Templates reviewed: .specify/templates/plan-template.md (Constitution Check gate applies as-is),
  spec-template.md, tasks-template.md (no changes required)
- Deferred TODOs: none
-->

# 01cloud-external-secret Constitution

## Core Principles

### I. Secrets Never Leak (NON-NEGOTIABLE)

This service moves cloud credentials (AWS keys, Vault tokens, GCP service accounts) between systems.

- Credential values, message payloads, Kubernetes Secret data and authentication tokens MUST NEVER be written to
  logs, error messages, status messages, events or the websocket.
- Logs MAY contain identifiers only: topic and queue names, namespaces, secret names, key names, environment IDs
  and byte counts.
- Errors that may embed user input (URLs, file contents, paths that might be inline key material) MUST be
  sanitised before they are returned or logged.
- Every change that touches a code path handling credentials MUST include a test asserting no secret value
  appears in its output.

Rationale: a single leaked log line exposes customer cloud accounts. This is the highest-impact failure mode
of the project.

### II. Secure by Default

- Dependencies MUST have no known vulnerabilities reachable from our code (`govulncheck` clean) before a release.
- Container images MUST be minimal (distroless/static) and run as non-root. Images MUST NOT require build-time
  secrets or private module access.
- New external connections MUST support TLS. Docs and examples MUST use TLS URLs (`wss://`, `amqps://`).
- Trust boundaries (broker-supplied file paths, kubeconfigs) MUST be documented in `SECURITY.md` when they are
  added or changed.
- Kubernetes access MUST follow least privilege. New resource types require a documented reason.

### III. Test-Backed Changes

- Behaviour changes MUST come with unit tests. Bug fixes MUST include a regression test that fails without the fix.
- Kubernetes interactions MUST be tested against fake clients (`k8s.io/client-go/.../fake`); brokers against fakes
  (`pstest`, in-memory queues). Unit tests MUST NOT require cloud access.
- `go test -race ./...`, `go vet`, `golangci-lint` and `govulncheck` MUST pass in CI before merge.

### IV. Contract Stability

The message schemas (`internal/models`), topic names, error codes (`helper/constants`) and the ESO resources we
create are contracts with the 01cloud control plane and with users' clusters.

- Changes to these contracts MUST be backward compatible, or be released as a MAJOR version with a migration note.
- New fields MUST be optional, with safe defaults.
- Contract changes MUST be recorded in `CHANGELOG.md` and reflected in `README.md`.

### V. Simplicity and Operability

- Prefer the standard library and existing dependencies. Each new dependency needs a reason in the plan.
- Configuration MUST come from environment variables, with an optional `.env` file, and MUST be documented in
  `README.md` and `.env.sample`.
- Failures MUST produce actionable, structured log lines and a status message with an error code, not silent drops.
- Start simple (YAGNI). Complexity MUST be justified in the plan's Complexity Tracking table.

## Technology and Dependency Policy

- Language: Go, kept on the latest stable release line (currently Go 1.27). The `go` directive and toolchain in
  `go.mod` MUST be updated within one minor release of a new Go version.
- Messaging: Google Cloud Pub/Sub (`cloud.google.com/go/pubsub/v2`) and RabbitMQ (`github.com/rabbitmq/amqp091-go`).
- Kubernetes: `k8s.io/client-go`, with `k8s.io/api` and `k8s.io/apimachinery` at matching versions.
- Storage: through `github.com/berrybytes/01cloud-store` only. Do not use databases directly.
- Dependencies are updated through Dependabot. Unmaintained or deprecated modules MUST be replaced when found.

## Development Workflow and Quality Gates

1. Non-trivial features follow Spec Kit: `/speckit-specify` → `/speckit-plan` → `/speckit-tasks` →
   `/speckit-implement`. The spec, plan and tasks are committed under `specs/NNN-<feature>/`.
2. Every plan MUST pass the Constitution Check, with Principles I–V listed explicitly, before tasks are generated.
3. Pull requests use Conventional Commits, update `CHANGELOG.md` (Unreleased) for user-visible changes, and need
   at least one maintainer review.
4. CI gates: build, vet, race-enabled tests, golangci-lint, govulncheck and Docker build. All must be green.
5. Security issues are handled privately per `SECURITY.md`.

## Governance

- This constitution overrides other development practices in this repository. Where guidance conflicts, it wins.
- Amendments are proposed by pull request that edits this file. The PR includes a Sync Impact Report and updates to
  any dependent templates or docs, and needs approval from a maintainer.
- Versioning follows semantic versioning. MAJOR: a principle is removed or redefined incompatibly. MINOR: a principle
  or section is added or materially expanded. PATCH: clarifications and wording.
- Reviewers MUST check compliance with this constitution, especially Principle I, on every pull request.

**Version**: 1.0.0 | **Ratified**: 2026-12-07 | **Last Amended**: 2026-12-07
