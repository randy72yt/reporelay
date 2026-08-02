# Security Policy

## Supported Version

Security fixes are applied to the latest released version of RepoRelay.

## Reporting a Vulnerability

Do not open a public issue for a vulnerability that could expose secrets, overwrite files outside the project, corrupt project memory, or execute unintended commands.

Use the repository's private security-reporting channel after the GitHub repository is created. Include affected versions, reproduction steps, impact, and any suggested mitigation.

## Security Boundaries

RepoRelay manages collaboration metadata under `.ai/` and selected provider instruction files. It does not automatically commit, push, reset, or modify application source. Provider Adapter paths are validated as project-relative paths, and lifecycle state updates use recoverable multi-file writes.
