# ADR-001: Implement the RepoRelay CLI in Go

Status: Accepted  
Date: 2026-08-01

## Context

RepoRelay v0.2 requires YAML parsing, atomic multi-file state changes, Git inspection, schema validation, and cross-platform distribution. Extending the prototype Bash scripts would make these behaviors difficult to test and maintain.

## Decision

Implement the canonical CLI as a Go program that builds into one executable. Machine-readable `.yaml` files use the JSON-compatible subset of YAML 1.2 and are parsed with the Go standard library. The legacy Bash scripts become compatibility wrappers and contain no independent protocol logic.

## Consequences

- Users receive a standalone executable without a language runtime.
- Core behavior can be unit and integration tested.
- The CLI has no third-party runtime or build dependency.
- Human-edited state must remain valid JSON-compatible YAML in schema version 1.
- Release automation must publish platform-specific binaries.
