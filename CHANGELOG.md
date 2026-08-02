# Changelog

## 0.2.0 - 2026-08-01

This release introduces the public **RepoRelay** name. AI Workspace Protocol remains the name of the versioned `.ai/` state format; the executable is `reporelay`.

### Added

- Standalone zero-dependency Go CLI.
- `init`, `context`, `start`, `finish`, and `check` core commands.
- Task, provider, migration, status, and doctor utilities.
- Canonical current-state, task, configuration, and session models.
- Single-active-session enforcement and recoverable multi-file updates.
- Git branch, commit, dirty-state, and changed-file capture.
- Generated latest handoff with append-only session history.
- JSON Schema Draft 2020-12 definitions.
- Non-destructive v0.1 migration.
- Serial Codex-to-DeepSeek example and end-to-end tests.
- Conversation-first Task review workflow with automatic AI-managed lifecycle commands.
- Required interactive single-or-multiple Provider selection during initialization.
- macOS, Linux, and Windows CI configuration.

### Changed

- Provider adapters are thin, role-independent protocol entry points.
- Machine-readable YAML uses the JSON-compatible YAML 1.2 subset.
- Legacy Bash tools delegate to the canonical Go CLI.
- Removed duplicate static templates and documentation; the Go template package and formal protocol are now the single sources of truth.
