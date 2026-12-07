# Contributing to 01cloud-external-secret

Thanks for helping improve `01cloud-external-secret`. This guide keeps contributions easy to review, test and ship safely.

## Before you start

- Check existing issues and pull requests before starting similar work.
- Open an issue first for non-trivial changes so we can agree on the direction.
- Read the [Code of Conduct](CODE_OF_CONDUCT.md).
- Do not report vulnerabilities in public issues. Follow [SECURITY.md](SECURITY.md).

## Development setup

Requirements:

- Go 1.27 or later (`go.mod` pins the toolchain; with `GOTOOLCHAIN=auto` Go downloads it for you)
- [golangci-lint](https://golangci-lint.run/) v2
- Docker (optional, for building the image)

```bash
git clone https://github.com/BerryBytes/01cloud-external-secret.git
cd 01cloud-external-secret
cp .env.sample .env   # fill in values for your broker and store
make test             # go test -race ./...
make lint             # golangci-lint run
make vuln             # govulncheck
make build            # bin/external-secret
```

## Spec-driven development (Spec Kit)

This repository uses [GitHub Spec Kit](https://github.com/github/spec-kit) for non-trivial features.
The project principles live in [`.specify/memory/constitution.md`](.specify/memory/constitution.md), and every plan
is checked against them.

1. Install the CLI: `uv tool install specify-cli`. Optionally run `specify integration switch <your-agent>` if you
   don't use Claude Code; switch back before committing.
2. In your AI agent, run the workflow from the repository root:
   - `/speckit-specify`: what and why, no technology choices
   - `/speckit-clarify` (optional)
   - `/speckit-plan`: technical plan, checked against the constitution
   - `/speckit-tasks`
   - `/speckit-analyze` (optional)
   - `/speckit-implement`
3. Commit the generated `specs/NNN-<feature>/` folder (spec, plan, tasks) with your code. Reviewers read the spec first.

Small bug fixes, documentation and dependency bumps don't need a spec.

## Pull requests

- Branch from `main` and use a descriptive branch name, e.g. `feat/vault-approle`, `fix/sync-ack`.
- Use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages, e.g. `fix(vault): ...`.
- Keep PRs focused. Add or update tests for behaviour changes.
- Make sure `make test lint vuln` passes locally. CI runs the same checks.
- Update `CHANGELOG.md` under **Unreleased** for user-visible changes.
- **Never log credentials or message payloads.** See the security model in [SECURITY.md](SECURITY.md).

## Reporting bugs

Please include:

- steps to reproduce, with expected and actual behaviour,
- Go version and how you run the service (binary, Docker, Kubernetes),
- broker (`MESSAGE_TYPE`) and store (`STORE_TYPE`) in use,
- provider (`aws`, `gcp`, `vault`) and External Secrets Operator version,
- logs, with any credentials removed.

## License

By contributing, you agree that your contributions are licensed under the [Apache License 2.0](LICENSE).
