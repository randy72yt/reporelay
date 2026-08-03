<div align="center">
  <img src="assets/reporelay.svg" alt="RepoRelay" width="640">
</div>

> **Build faster. Repeat less. Spend fewer tokens.**
>
> Token-efficient, Git-native handoffs between Codex, Claude Code, Qoder, DeepSeek, Gemini, and other AI coding agents.

**RepoRelay helps humans and automated agents switch AI coding tools without paying the context cost again.** It gives the incoming agent a small, current, repository-owned handoff instead of requiring another full repository scan or a copy of the previous chat. The human or an external orchestrator may choose the next agent; RepoRelay preserves the state between them.

RepoRelay implements **AI Workspace Protocol v0.2**, the versioned file and session format under `.ai/`.

[English](README.md) | [中文](README.zh-CN.md)

## What is RepoRelay?

RepoRelay lets you route work between different AI tools while keeping collaboration fast, focused, and cost-efficient. Each tool can continue the same software project without sharing chat history or scanning the entire repository again.

RepoRelay stores stable project knowledge, current work state, tasks, decisions, and session handoffs under `.ai/`. One AI finishes a bounded session, records its result, and another AI continues later from a small generated context.

The human or an external automation decides which AI should handle each task. RepoRelay is the continuity layer beneath that decision: it records what happened, what was validated, what remains, and which files matter next.

```text
Codex implements a feature
        ↓
RepoRelay records result and next action
        ↓
DeepSeek validates the feature
        ↓
RepoRelay records findings and handoff
        ↓
Qoder evaluates an architecture change
```

AI Workspace Protocol v0.2 is intentionally serial: only one session may be active at a time.

## Why It Still Matters When Agents Are Automated

Automation decides **who runs next**. RepoRelay answers **what the next agent needs to know**.

- Agent runtimes, vendors, chat histories, and context windows remain separate.
- Autonomous agents can still repeat discovery, lose decisions, or hand off an unverified result.
- Repository-local state survives provider changes, expired chats, orchestration products, and individual developers.
- Structured tasks, validation, blockers, and next actions make automated runs auditable and recoverable.

If one orchestrator owns every agent, retains complete durable memory, and is inexpensive to keep forever, RepoRelay may add little. It is most valuable when work crosses tools, sessions, people, CI jobs, or orchestration systems.

## What You Gain

- **Lower AI cost:** avoid repeatedly sending the same repository context and project explanation.
- **Faster handoffs:** switch from Codex to DeepSeek, Qoder, Claude, Gemini, or another tool without rebuilding context from scratch.
- **Smaller prompts:** load the current task, latest handoff, and relevant references instead of the entire project history.
- **Use the right tool for the price:** route each task to the AI whose capability and token cost best fit the work.
- Keep decisions, unfinished work, validation, and next actions from disappearing with chat history.
- Let the AI maintain task and handoff records automatically instead of adding project-management work for developers.
- Resume work from a concise current-state summary rather than reading every historical document.

The normal user experience remains conversational. RepoRelay commands are an implementation mechanism for the AI, not a daily checklist for the developer.

## When to Use RepoRelay

RepoRelay is a good fit when a project lasts across multiple AI sessions, may switch between two or more AI tools, or needs auditable decisions and handoffs. It is especially useful for ongoing product development, maintenance, testing, review, and research.

RepoRelay is usually unnecessary for a one-off question or a tiny change completed in one conversation. It is not a parallel multi-agent orchestrator and does not compete with one; it can provide a portable handoff layer underneath one.

## Core Principles

- The repository is the source of truth; chat history is disposable.
- Current state is separate from historical records.
- Provider and role are separate; any AI may perform any role.
- Startup context is minimal and task-focused.
- RepoRelay records intent and handoff; Git records exact code changes.
- RepoRelay never commits, pushes, resets, or edits application source automatically.

## Recommended Provider Practices

Recommendations balance result quality, context size, and token cost. They are not capability restrictions.

| Provider | Recommended use |
|---|---|
| OpenAI Codex | Requirement analysis, implementation, bug fixing, refactoring, and engineering execution |
| Qoder | Architecture design, technical planning, and solution evaluation |
| DeepSeek | Test design, debugging, edge-case analysis, and risk validation |
| Claude | Code review, maintainability analysis, documentation, and quality assessment |
| Gemini | External research, technology exploration, solution comparison, and information synthesis |

A project may enable only the providers it needs. The role is selected for each session:

```json
{
  "provider": "deepseek",
  "role": "developer",
  "task": "TASK-012"
}
```

## Install Once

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

Or build from source with Go 1.24 or newer:

```bash
git clone https://github.com/randy72yt/reporelay.git
cd reporelay
go install ./cmd/reporelay
```

Initialize RepoRelay once in the project:

```bash
cd your-project
reporelay init
```

RepoRelay displays a required provider menu and installs the best available lifecycle integration for each selection. Enter one number or several comma-separated numbers:

```text
Select one or more AI providers for this project:
  1. OpenAI Codex   requirements and engineering execution
  2. Qoder          architecture and technical planning
  3. DeepSeek       testing, debugging, and risk validation
  4. Claude         review, maintainability, and documentation
  5. Gemini         research and solution comparison
Enter one or more numbers separated by commas: 1,2
```

The selection only describes the tools used now. Add or re-enable one later with `reporelay provider add <id>`, disable one with `reporelay provider disable <id>`, and inspect the current selection with `reporelay provider list`. Automation and CI may skip the menu with repeatable `--provider` flags.

After initialization, ask the first AI to inspect the project and prepare the initial RepoRelay project summary for your review. You do not need to edit YAML manually.

## Daily Use: Just Talk to the AI

1. Discuss the requirement normally. No Task or Session is required while the idea is still exploratory.
2. When the requirement is clear, tell the AI: **“Draft a RepoRelay task for my review. Do not execute it yet.”**
3. Review the task in the conversation and request changes if needed.
4. Tell the AI: **“Approved. Execute this task.”**
5. The AI automatically creates the Task, starts the Session, performs and validates the work, then finishes the Session and writes the handoff.
6. When switching tools, tell the next AI: **“Read the current RepoRelay context and continue the project.”**

### Example Conversation: Switching Between AI Tools

You do not need to explain the project again when changing tools. Open the next AI in the same repository and tell it to read RepoRelay before giving it the next job.

```text
① Start in Codex

You: Read the current RepoRelay context, then help me discuss and implement
     the next task. Show me the Task for review before executing it.

Codex: [reads the project state, discusses the requirement, shows the Task,
        and executes it after you approve]

You: Record the result and prepare a handoff. I am switching to DeepSeek.

Codex: [finishes its Session and records what changed, validation results,
        remaining risks, and the recommended next step]

                         ↓ open DeepSeek in the same repository

② Continue in DeepSeek

You: Read the current RepoRelay context and the latest handoff. Review the work
     completed by Codex, then continue with the recommended next step.

DeepSeek: [loads Codex's result, works on the next step, and records its result]

You: Record the result and prepare a handoff. I am switching to Qoder.

                         ↓ open Qoder in the same repository

③ Continue in Qoder

You: Read the current RepoRelay context and the latest handoff. Continue from
     where DeepSeek stopped. Show me a Task for review before executing it.

Qoder: [loads the latest state and continues without asking you to explain the
       repository or repeat the previous conversations]
```

The provider names are only examples. You may switch between any two or more AI tools, in any order, and you do not need to declare the full sequence in advance. During normal use, the developer does not manually run `reporelay context`, `reporelay start`, or `reporelay finish`.

## Lifecycle and Automation

| Command | Purpose |
|---|---|
| `reporelay init` | Install complete v0.2 project memory and selected adapters |
| `reporelay context` | Generate minimal task-focused startup context |
| `reporelay start` | Begin the project's only active session |
| `reporelay finish` | Finalize a session and generate the handoff |
| `reporelay checkpoint` | Persist progress before compaction or interruption |
| `reporelay recover` | Safely finalize an interrupted active session |
| `reporelay check` | Validate structure, state, references, and lifecycle |

Additional utilities:

```bash
reporelay status
reporelay doctor
reporelay context --json
reporelay next --json
reporelay events --jsonl
reporelay integrate list
reporelay provider add custom --instruction-file CUSTOM.md
reporelay provider disable custom
reporelay provider list
reporelay migrate --dry-run
```

External orchestrators should consume the JSON/JSONL commands rather than parse human-facing Markdown. Native hooks invoke lifecycle commands automatically where the provider exposes a stable project hook API.

## Project Memory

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
└── history/
    ├── events.jsonl
    └── sessions/
```

Every incoming AI normally needs only `reporelay context` plus the files referenced by its task. Older sessions and unrelated decisions are loaded only on demand.

## Migration

RepoRelay detects v0.1 projects and migrates them without deleting legacy memory:

```bash
reporelay migrate --dry-run
reporelay migrate
```

Legacy files are preserved under `.ai/legacy-v0.1/` for review.

## Development

```bash
make check
make build
```

The automated suite covers initialization, strict validation, single-session enforcement, Codex-to-DeepSeek handoff, provider management, and non-destructive migration. CI targets macOS, Linux, and Windows; the CLI also supports WSL through the Linux build.

## Documentation

- [Formal v0.2 protocol](docs/protocol-v0.2.md)
- [Installation guide](INSTALL.md)
- [Workflow](docs/workflow.md)
- [Architecture](docs/architecture.md)
- [Architecture decisions](docs/adr/)
- [Roadmap](ROADMAP.md)
- [Changelog](CHANGELOG.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## License

MIT
