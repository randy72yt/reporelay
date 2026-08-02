# ADR-002: Commit the Latest Handoff View

Status: Accepted  
Date: 2026-08-01

## Context

Some AI products can read repository files but cannot run the RepoRelay CLI. They still need a small, current handoff without reading session history.

## Decision

`.ai/HANDOFF.md` is a committed generated view of the latest finalized session. The referenced YAML session record remains canonical.

## Consequences

- Tools without CLI execution can continue work.
- `reporelay check` must detect a stale or inconsistent handoff.
- Users should not edit the generated view directly.
