# ADR-003: Schema Dialect and Session Retention

Status: Accepted  
Date: 2026-08-01

## Context

RepoRelay needs portable machine-readable validation and a predictable policy for collaboration history.

## Decision

Use JSON Schema Draft 2020-12 for published schemas. Retain finalized session records by default and never delete them automatically. Future archive commands may move old records explicitly without changing their IDs.

## Consequences

- Validators can use a current, widely supported schema dialect.
- Historical handoffs remain auditable.
- Large projects may later need explicit archival tooling.
