# RepoRelay: AI Workspace Protocol v0.2 Design

Status: Accepted  
Protocol version: 0.2  
Schema version: 1

## 1. Purpose

AI Workspace Protocol (implemented by RepoRelay) is a Git-native, provider-independent handoff protocol for serial AI-assisted software development.

It allows one AI tool to stop work and another AI tool to continue with a small, reliable project context. The incoming tool does not need previous chat history or a full repository scan.

```text
Load current context
        ↓
Start one task session
        ↓
Perform and validate work
        ↓
Record results and next actions
        ↓
Another AI continues later
```

Protocol v0.2 focuses on serial handoff. Parallel scheduling is outside its scope.

## 2. Goals

- Provide deterministic, task-focused startup context.
- Preserve state across different AI products.
- Support any subset of providers.
- Allow any provider to perform any role.
- Record outcomes, validation, risks, blockers, and next actions.
- Use Git for code history instead of duplicating diffs.
- Detect incomplete, stale, or inconsistent project memory.
- Remain usable manually when the CLI is unavailable.
- Minimize context size and token cost.
- Support future migration without silent breakage.

## 3. Non-Goals

Version 0.2 does not:

- Run agents concurrently.
- Call provider APIs or select models automatically.
- Replace Git or external task systems.
- Merge conflicting source changes.
- Require every supported provider.
- Permanently bind a provider to one role.
- Store complete source diffs in session records.
- Commit or push user code automatically.

## 4. Design Principles

1. **One source of truth per state.** Generated views must not become competing state.
2. **Stable knowledge and active state are separate.** Project purpose and architecture change less often than tasks and handoffs.
3. **Current state and history are separate.** Startup reads current state; history is loaded only when referenced.
4. **Provider and role are separate.** A provider identifies the tool; a role identifies one session's responsibility.
5. **Context is progressive.** Return minimal context first, then reference task-relevant files.
6. **RepoRelay records intent; Git records code.** RepoRelay stores why, outcome, validation, and next actions; Git stores exact changes.
7. **Manual and automated workflows are equivalent.** CLI operations must have documented file-level equivalents.
8. **The protocol is provider-independent.** Core state cannot depend on one vendor's API or instruction format.
9. **RepoRelay owns collaboration metadata.** It modifies `.ai/` and selected provider adapters, not application source.
10. **Serial handoff comes before orchestration.** Schema version 1 permits at most one active session.

P0 through P4 must preserve these principles.

## 5. Terminology

| Term | Meaning |
|---|---|
| Provider | An AI product or tool, such as Codex, Qoder, or DeepSeek |
| Role | A session responsibility, such as developer, architect, tester, reviewer, or researcher |
| Task | A unit of work with an objective and acceptance criteria |
| Session | One provider working on one task during one bounded period |
| Handoff | Results and continuation instructions created when a session ends |
| Project memory | Stable knowledge, active state, and collaboration history under `.ai/` |

## 6. Directory Structure

```text
.ai/
├── MANIFEST.yaml
├── config.yaml
├── PROJECT.md
├── RULES.md
├── ARCHITECTURE.md
├── STATUS.yaml
├── TASKS.yaml
├── HANDOFF.md
├── decisions/
│   └── ADR-001.md
└── history/
    └── sessions/
        └── session-20260801-codex-001.yaml
```

Provider adapters remain at the repository root when required by a tool:

```text
AGENTS.md
QODER.md
DEEPSEEK.md
CLAUDE.md
GEMINI.md
```

Only selected provider adapters are installed.

### 6.1 Canonical files

| File | Responsibility |
|---|---|
| `MANIFEST.yaml` | Protocol version, schema version, and canonical path index |
| `config.yaml` | Enabled providers and Git/session policy |
| `PROJECT.md` | Purpose, users, scope, stack, and stable constraints |
| `RULES.md` | Provider-independent collaboration and engineering rules |
| `ARCHITECTURE.md` | Current architecture and component boundaries |
| `STATUS.yaml` | Current phase, task, session, blockers, and latest handoff |
| `TASKS.yaml` | Canonical lightweight task registry |
| `decisions/*.md` | Architecture and product decision records |
| `history/sessions/*.yaml` | Append-only finalized session records |

`HANDOFF.md` is a generated human-readable view of the latest finalized session. The referenced session file is canonical.

`reporelay context` generates startup context on demand. Any future cached context file must be marked generated and non-canonical.

In schema version 1, files with a `.yaml` extension use the JSON-compatible subset of YAML 1.2. This keeps the CLI deterministic and dependency-free while remaining compatible with JSON and YAML tooling.

## 7. Manifest Model

```json
{
  "awp_version": "0.2",
  "schema_version": "1",
  "paths": {
    "config": ".ai/config.yaml",
    "project": ".ai/PROJECT.md",
    "rules": ".ai/RULES.md",
    "architecture": ".ai/ARCHITECTURE.md",
    "status": ".ai/STATUS.yaml",
    "tasks": ".ai/TASKS.yaml",
    "handoff": ".ai/HANDOFF.md",
    "decisions": ".ai/decisions",
    "sessions": ".ai/history/sessions"
  }
}
```

The manifest stores metadata and paths only. Provider enablement belongs exclusively in `config.yaml`.

## 8. Configuration Model

```json
{
  "providers": {
    "codex": { "enabled": true, "instruction_file": "AGENTS.md" },
    "deepseek": { "enabled": true, "instruction_file": "DEEPSEEK.md" }
  },
  "session": { "allow_multiple_active": false },
  "git": {
    "warn_on_dirty_start": true,
    "require_clean_start": false,
    "require_commit_on_finish": false
  }
}
```

Rules:

- Unknown providers are allowed when they declare a unique ID and instruction file.
- Disabled providers do not require instruction files.
- `allow_multiple_active` must be `false` in schema version 1.
- Fresh interactive initialization requires at least one provider. One or several providers may be selected, and migrated projects may add providers later.

## 9. Status Model

`STATUS.yaml` is the canonical current-state document.

```json
{
  "updated_at": "2026-08-01T17:30:00Z",
  "phase": "development",
  "active_task": "TASK-012",
  "active_session": null,
  "latest_session": "session-20260801-codex-001",
  "summary": "Status parsing is implemented; validation tests remain.",
  "blockers": [],
  "next_actions": ["Add invalid input test cases."],
  "references": {
    "decisions": ["ADR-003"],
    "files": ["scripts/reporelay-check.sh", ".ai/STATUS.yaml"]
  }
}
```

Rules:

- All fields in the example are required, but nullable fields may contain `null`.
- `active_session` is `null` or references exactly one active session.
- `latest_session` references the most recently ended session.
- References contain only files and decisions relevant to current work.
- Status is updated whenever a session starts or ends.

## 10. Task Model

`TASKS.yaml` remains lightweight so RepoRelay can coexist with external issue trackers.

```json
{
  "tasks": [{
    "id": "TASK-012",
    "title": "Implement minimal context generation",
    "status": "in_progress",
    "priority": "P1",
    "role": "developer",
    "owner": null,
    "objective": "Generate task-focused context without a repository scan.",
    "acceptance": ["Output includes current state and latest handoff."],
    "dependencies": [],
    "external_ref": null,
    "created_at": "2026-08-01T16:00:00Z",
    "updated_at": "2026-08-01T17:30:00Z"
  }]
}
```

Task lifecycle:

```text
created → planned → in_progress → review → completed → archived
                         └──────→ blocked
```

Task IDs are stable and unique. The recommended role does not restrict provider selection. Completed tasks must satisfy or explicitly waive their acceptance criteria.

## 11. Session Model

```json
{
  "id": "session-20260801-codex-001",
  "provider": "codex",
  "role": "developer",
  "task": "TASK-012",
  "status": "completed",
  "started_at": "2026-08-01T16:10:00Z",
  "finished_at": "2026-08-01T17:30:00Z",
  "objective": "Implement status parsing and context output.",
  "git": {
    "start_branch": "feature/context", "start_commit": "abc1234",
    "end_branch": "feature/context", "end_commit": "def5678",
    "dirty_at_start": false, "dirty_at_finish": false
  },
  "result": {
    "summary": "Implemented status parsing and minimal context output.",
    "files_changed": ["scripts/reporelay-context.sh"],
    "validation": [{ "command": "go test ./...", "result": "passed" }],
    "decisions": [], "blockers": [], "risks": [],
    "next_actions": ["Add invalid input test cases."]
  }
}
```

Final session statuses:

- `completed`: The objective was achieved.
- `partial`: Useful work was completed, but the objective remains unfinished.
- `blocked`: Work requires a recorded external decision or state change.
- `abandoned`: The session ended without a reusable result; a reason is required.

Finalized session history is append-only. Corrections use a new record that references the corrected session.

## 12. Session Lifecycle

```text
No active session
        ↓ reporelay start
Active session
        ├── finish: completed
        ├── finish: partial
        ├── finish: blocked
        └── finish: abandoned
                ↓
Immutable session record
                ↓
STATUS.yaml and HANDOFF.md updated
                ↓
No active session
```

### 12.1 Start transaction

`reporelay start` must:

1. Validate the project.
2. Reject a second active session.
3. Confirm the task exists.
4. Record provider, role, task, time, branch, commit, and dirty state.
5. Move the task to `in_progress` when appropriate.
6. Set `STATUS.yaml.active_session`.
7. Apply all state changes atomically or restore the previous state.

### 12.2 Active work

- Source changes remain governed by the AI tool and Git.
- Important decisions are recorded as ADRs.
- No completed handoff exists until the session finishes.
- Starting another session is prohibited.

### 12.3 Finish transaction

`reporelay finish` must:

1. Confirm the session is active.
2. Require a result summary.
3. Collect or accept changed files and ending Git state.
4. Require validation results or a reason validation was not run.
5. Require blockers for `blocked`.
6. Require next actions for `partial` and `blocked`.
7. Finalize the session record.
8. Update the task and current status.
9. Generate `HANDOFF.md`.
10. Clear the active session atomically.

## 13. Minimal Context Strategy

### Level 1: Always included

- Project name and one-sentence purpose.
- Phase and status summary.
- Active task and session state.
- Latest handoff summary.
- Blockers and next actions.
- Git branch, commit, and dirty state.

### Level 2: Referenced by default

- Task acceptance criteria.
- Relevant decisions and architecture sections.
- Relevant source files.

### Level 3: Loaded only on demand

- Older sessions and unrelated decisions.
- Completed tasks.
- Full project documentation.
- Repository-wide source inspection.

`reporelay context --full` may include Level 2 content but must not load all Level 3 history automatically.

## 14. Five Core Commands

The commands below are protocol primitives. In normal interactive use, a provider adapter executes them automatically. The human workflow is:

```text
Natural-language discussion
        ↓
AI presents a Task draft
        ↓
Human reviews and approves execution
        ↓
AI creates the Task and starts the Session
        ↓
AI works, validates, finishes, and reports the handoff
```

Exploratory conversation does not require a Task or Session. Approval is the boundary between discussion and recorded execution. A provider must not ask the user to run lifecycle commands when the provider can execute them itself.

### 14.1 `reporelay init`

```bash
reporelay init
reporelay init --provider codex --provider deepseek
```

Interactive initialization presents a required single-or-multiple provider selection. Repeatable `--provider` flags provide the non-interactive equivalent. The command initializes complete core templates, installs only selected adapters, records versions, avoids destructive overwrites, and runs validation. Providers may be added or disabled later without rewriting history.

### 14.2 `reporelay context`

```bash
reporelay context
reporelay context --provider codex
reporelay context --task TASK-012
reporelay context --full
reporelay context --json
```

Reads canonical RepoRelay state rather than scanning the repository, adds Git metadata, returns relevant references, warns about stale state, and never modifies project state.

### 14.3 `reporelay start`

```bash
reporelay start --provider codex --role developer --task TASK-012
```

Enforces one active session, captures task and Git starting state, updates status atomically, and returns a session ID with startup context.

### 14.4 `reporelay finish`

```bash
reporelay finish \
  --status partial \
  --summary "Implemented status parsing" \
  --next "Add invalid YAML tests"
```

Captures outcome, changed files, validation, risks, blockers, and next actions; finalizes history; updates state; and generates the latest handoff.

### 14.5 `reporelay check`

```bash
reporelay check
reporelay check --strict
```

Validation covers:

- Required files and directories.
- YAML schema and required fields.
- Task, session, decision, and file references.
- Single-active-session lifecycle consistency.
- Placeholders and incomplete content.
- Recorded Git commits and dirty-state warnings.

Exit codes:

- `0`: Valid.
- `1`: Protocol errors.
- `2`: Strict-mode failures or actionable warnings.

### 14.6 Compatible Product Extensions

RepoRelay 0.3 adds commands that preserve the v0.2 lifecycle rather than changing its canonical semantics:

```bash
reporelay checkpoint --summary "Current progress" --next "Continue parsing"
reporelay recover --reason "Agent process ended unexpectedly"
reporelay status --json
reporelay next --json
reporelay events --jsonl
```

A checkpoint is an append-only progress record inside the active Session. It does not finalize the Session. Recovery finalizes an interrupted Session as `partial`, retains its checkpoints, and provides a review-first next action.

`events.jsonl` is an append-only interoperability stream. Canonical current state remains `STATUS.yaml`, `TASKS.yaml`, and the referenced Session records. Consumers must not reconstruct current state from events alone.

## 15. Provider Adapter Contract

A provider adapter is intentionally thin. It must instruct the AI to:

1. Run or read `reporelay context` before work.
2. Follow `.ai/RULES.md`.
3. Work within the assigned task and role.
4. Record decisions when required.
5. Run `reporelay finish`, or perform its documented manual equivalent, before stopping.

Provider integrations may additionally install documented project lifecycle hooks. Hook failure must not corrupt canonical state, and tools without stable hooks must retain the instruction-file/manual fallback.

Recommended provider responsibilities may optimize quality and token cost, but they are advisory. Adapters cannot redefine canonical state or duplicate the full core protocol.

## 16. Manual Fallback

When the CLI is unavailable:

1. Read `STATUS.yaml`, the active task, and `HANDOFF.md`.
2. Create an active session record.
3. Set `STATUS.yaml.active_session`.
4. Perform and validate work.
5. Finalize the session record.
6. Update the task and status.
7. Regenerate `HANDOFF.md` from the finalized session.

Manual edits must satisfy the same schema and lifecycle rules as CLI operations.

## 17. Safety and Atomicity

- Commands validate temporary output before replacing canonical files.
- Existing project memory is not overwritten without an explicit migration or force option.
- `start` and `finish` update all related files or leave them unchanged.
- Failed commands explain recovery steps.
- The CLI never commits, pushes, resets, or deletes source changes automatically.
- Session IDs are unique without provider-global state.

## 18. Versioning and Migration

- Protocol version describes workflow semantics.
- Schema version describes machine-readable formats.
- Readers reject unsupported major schema versions.
- Unknown optional fields are preserved when possible.
- Migration provides a dry run and recoverable backup.
- v0.1 projects remain detectable when automatic migration is unavailable.

Initial mapping:

| v0.1 | v0.2 |
|---|---|
| `AI_RULES.md` | `RULES.md` |
| `CURRENT_STATUS.md` | `STATUS.yaml` |
| `TASKS.md` | `TASKS.yaml` |
| Latest `HANDOFF.md` | One session record plus generated `HANDOFF.md` |
| Provider flags in multiple files | `config.yaml` |

The first migration must not delete legacy files automatically.

## 19. Delivery Plan

### P0: Prototype consistency

- Copy complete templates during initialization.
- Use one required-file list and one provider configuration.
- Install executable scripts correctly.
- Detect placeholders and missing required content.
- Add isolated init/check tests.
- Remove duplicated provider rules.

### P1: Serial handoff loop

- Add the v0.2 state models.
- Implement `init`, `context`, `start`, `finish`, and `check`.
- Enforce one active session.
- Capture Git metadata and generate handoffs.

### P2: Pluggable providers

- Separate provider from role.
- Support any provider subset and custom adapters.
- Keep adapters thin and provider-specific.

### P3: Schema reliability

- Publish JSON Schemas.
- Add strict lifecycle and reference validation.
- Add migration and end-to-end tests.
- Validate macOS, Linux, and WSL behavior.

### P4: User experience

- Add concise status output and task-focused context.
- Add diagnostics and repair guidance.
- Add realistic examples and integration guides.
- Add safe session-history retention policies.

## 20. v0.2 Acceptance Criteria

Version 0.2 is complete when:

- Projects can enable any provider subset.
- Startup context does not require a repository-wide scan.
- Exactly one session can be active.
- Every final session status creates a valid handoff.
- Another provider can continue from current state and references.
- Validation detects structure, schema, reference, placeholder, and lifecycle problems.
- Git metadata is recorded without automatic source mutation.
- Core workflows have isolated automated tests.
- Provider adapters contain only provider-specific integration.
- v0.1 projects can be detected and migrated without destructive loss.

## 21. Implementation Decisions

The runtime implementation choices are recorded in:

- `docs/adr/ADR-001-go-cli.md`
- `docs/adr/ADR-002-generated-handoff.md`
- `docs/adr/ADR-003-schema-and-retention.md`
