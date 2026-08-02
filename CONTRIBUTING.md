# Contributing to RepoRelay

Thank you for improving RepoRelay.

## Before Opening a Change

- Read `docs/protocol-v0.2.md`.
- Keep the protocol provider-independent and serial by default.
- Avoid duplicating canonical state, templates, or documentation.
- Discuss schema or lifecycle changes before implementation.

## Development

Requirements: Go 1.24 or newer.

```bash
go test ./...
go vet ./...
go build ./cmd/reporelay
```

Changes to lifecycle behavior should include an integration test. Changes to machine-readable state should update the relevant JSON Schema and protocol documentation.

## Pull Requests

Describe:

- The problem being solved.
- The behavior and files changed.
- Validation performed.
- Compatibility or migration impact.

Keep changes focused and do not include unrelated formatting or generated artifacts.
