# RepoRelay v0.2 Workflow

RepoRelay coordinates serial work. Only one session may be active.

The workflow is conversation-first. The developer discusses requirements and approves a Task in natural language. A capable AI tool performs the CLI lifecycle automatically.

## Discuss and Approve

Exploration does not require a Task or Session. When asked, the AI drafts the Task in the conversation without executing it. After the user approves, the AI records the Task and starts work automatically.

## Receive Context

The AI runs `reporelay context --provider <id>`. It reads the active task, latest handoff, blockers, next actions, and only the referenced files.

## Start

After approval, the AI runs:

```bash
reporelay start --provider <id> --role <role> --task <task-id>
```

Provider identifies the AI product. Role identifies this session's responsibility. They are independent.

## Work

Follow `.ai/RULES.md`, existing architecture, and recorded decisions. Keep changes within the task and validate the result.

Before context compaction or an unexpected pause, a native hook or the AI runs:

```bash
reporelay checkpoint --summary "Current progress" --next "Exact continuation step"
```

If the process ends without a final handoff, the next operator runs `reporelay recover` before starting a new Session.

## Finish

The AI runs `reporelay finish` before switching tools. It records:

- Outcome and changed files.
- Validation commands and results.
- Decisions and risks.
- Blockers and next actions.

Use `completed`, `partial`, `blocked`, or `abandoned` as the final session status. Partial and blocked work must provide a next action.

## Continue

The next AI reads the newly generated context and begins a new session. Historical sessions are loaded only when the current state references them.

External orchestrators use `context --json`, `status --json`, `next --json`, and `events --jsonl`. Human-facing Markdown is not a stable machine API.
