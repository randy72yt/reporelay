# Installing RepoRelay v0.2

## Release Installation

macOS or Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/randy72yt/reporelay/main/scripts/install.sh | sh
```

Homebrew:

```bash
brew install randy72yt/reporelay/reporelay
```

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/randy72yt/reporelay/main/scripts/install.ps1 | iex
```

Release archives are verified against the published SHA-256 checksum list before installation.

## Build Requirements

- Go 1.24 or newer when building from source.
- Git for source-state metadata.
- macOS, Linux, Windows, or WSL.

## Build

```bash
git clone https://github.com/randy72yt/reporelay.git
cd reporelay
go build -o bin/reporelay ./cmd/reporelay
```

Move `bin/reporelay` to a directory on your `PATH`, or install it with:

```bash
go install ./cmd/reporelay
```

## Initialize a Project

Run RepoRelay from the existing project's root:

```bash
cd /path/to/project
reporelay init
```

RepoRelay shows a required provider menu. Select one provider with one number, or several providers with comma-separated numbers. A fresh interactive initialization cannot continue without a selection.

For non-interactive automation, pass one or more explicit providers:

```bash
reporelay init --provider codex --provider qoder
```

RepoRelay creates collaboration metadata under `.ai/`, installs the selected provider adapters, and configures documented native lifecycle hooks where available. Existing JSON settings are merged rather than replaced. It does not modify application source.

Inspect or reinstall integrations with:

```bash
reporelay integrate list
reporelay integrate install
reporelay integrate install gemini
```

## Configure Project Memory

You do not need to edit RepoRelay state or create Tasks manually. Open the selected AI tool and say:

> Read the RepoRelay instructions, inspect this project, and draft the initial project and architecture summaries for my review. Do not start implementation work.

After you approve the summaries, ask the AI to save them and run the RepoRelay validation. Machine-readable state uses JSON-compatible YAML 1.2, but normal users should not need to edit it directly.

## Normal Use

Discuss work with the AI in natural language. Exploration does not require a Task or Session.

When the requirement is ready:

1. Say: **“Draft a RepoRelay Task for my review. Do not execute it yet.”**
2. Review and revise the Task in the conversation.
3. Say: **“Approved. Execute this Task.”**
4. The AI creates the Task, starts the Session, works, validates, and records the final handoff automatically.
5. When changing tools, say: **“Read the current RepoRelay context and continue the project.”**

The developer should not normally run `reporelay context`, `reporelay start`, or `reporelay finish`. They are protocol primitives used automatically by provider adapters.

## Manual and Automation Reference

The underlying sequence is available for CI, debugging, or AI tools without command execution:

```bash
reporelay context --provider codex
reporelay task add --id TASK-001 --title "Example" --objective "Complete the example"
reporelay start --provider codex --role developer --task TASK-001
reporelay finish --status completed --summary "Done" --validation "go test ./...=passed"
```

## Provider Management

```bash
reporelay provider list
reporelay provider add custom --instruction-file CUSTOM.md
reporelay provider disable custom
reporelay provider add custom # Re-enable with its existing Adapter path
```

`add` installs or re-enables a provider. `disable` stops using it while preserving its adapter file to avoid destructive cleanup. These changes do not affect historical sessions.

## Validation and Diagnosis

```bash
reporelay check
reporelay check --strict
reporelay doctor
```

Strict mode treats template placeholders as errors. `doctor` reports repair guidance but does not silently rewrite project memory.

## Update and Uninstall

```bash
reporelay update --check
reporelay update --yes
reporelay uninstall
reporelay uninstall --yes
```

Uninstall removes only the executable. Repository `.ai/` state and provider integrations are preserved so project history is not destroyed accidentally. The POSIX installer also supports `scripts/install.sh --uninstall`; PowerShell supports `scripts/install.ps1 -Uninstall`.

## Migrate from v0.1

```bash
reporelay migrate --dry-run
reporelay migrate
```

Migration preserves the original files in `.ai/legacy-v0.1/`. Review the migrated status and create current tasks before starting work.

## Legacy Script Wrappers

The source repository retains compatibility wrappers:

```bash
scripts/reporelay-init.sh --provider codex
scripts/reporelay-check.sh --strict
```

They delegate to the Go CLI and do not contain separate protocol logic.
