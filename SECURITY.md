# Security Policy

## Supported versions

Security updates are provided for the latest commit on the default branch (`main`).

## Reporting a vulnerability

Please report vulnerabilities privately. **Do not open a public issue.**

- Preferred: open a private advisory from the repository's **Security** tab
  ("Report a vulnerability").
- If that is unavailable, contact the maintainers privately through GitHub.

Please include:

- a clear description of the issue and its impact,
- steps to reproduce,
- a proof of concept, if available,
- a suggested fix (optional).

## Response process

- Acknowledgement: within 3 business days
- Initial triage: within 7 business days
- Fix timeline: depends on severity and complexity
- Coordinated disclosure once a fix is available

We follow responsible disclosure and may ask for a reasonable embargo period until a fix is released.

## Security model and trust boundaries

This service handles cloud credentials, so please keep the following in mind when deploying or contributing.

- **The message broker is trusted.** Messages on the `external-secret` and `external-secret-sync` topics
  carry provider credentials (AWS access keys, Vault tokens) and **file paths** that the service reads from
  its own filesystem: `kubeconfig_path`, `gcp_credential.service_account` and `plugin_url`. Anyone able to
  publish to these topics can make the service read files it has access to and act on any cluster whose
  kubeconfig it can reach. Restrict publish rights on the topics or queues to the 01cloud control plane only.
- **Use TLS for the broker and API.** Use `amqps://` for `RABBITMQ_URL` and `wss://` for `API_SERVER`.
- **Never log payloads.** Message bodies, Kubernetes Secret data and credentials must never be logged or sent
  to the websocket. The codebase enforces this with tests (`helper/message/log_test.go`,
  `internal/connection/websocket_test.go`). Contributions that add logging of request structs will be rejected.
- **Least privilege in Kubernetes.** The kubeconfigs given to the service need rights only to manage
  Namespaces, Secrets, `SecretStore` and `ExternalSecret` resources in the target namespaces.
- **Dependencies** are monitored by Dependabot and `govulncheck` in CI.
