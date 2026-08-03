# RepoRelay Architecture

RepoRelay is a continuity layer, not a model router. A human or external orchestrator chooses the next agent. RepoRelay keeps the repository-owned state that the next agent consumes.

```mermaid
flowchart LR
    U["Human or orchestrator"] --> A["AI coding agent"]
    A --> H["Provider hook or portable wrapper"]
    H --> C["RepoRelay CLI"]
    C --> S[".ai canonical state"]
    C --> E["JSON / JSONL interface"]
    S --> N["Next AI coding agent"]
    E --> O["External orchestrator or CI"]
    G["Git code history"] --> C
    C --> G
```

## Layers

1. **Protocol state:** project knowledge, tasks, current status, sessions, checkpoints, decisions, and an append-only event stream.
2. **Lifecycle engine:** enforces one active session and recoverable state transitions.
3. **Provider integration:** native lifecycle hooks where the provider exposes a stable API; repository instructions and portable wrappers elsewhere.
4. **Orchestrator interface:** `context --json`, `status --json`, `next --json`, and `events --jsonl`.
5. **Git boundary:** RepoRelay records intent and handoffs; Git records exact source changes.

## Integration capability

| Provider | Integration | Guarantee |
|---|---|---|
| Codex | Project hooks, Skill, and `AGENTS.md` | Context injection and compaction checkpoint when project hooks are allowed |
| Claude Code | Project lifecycle hooks and `CLAUDE.md` | Context injection and compaction checkpoint |
| Gemini CLI | Project lifecycle hooks and `GEMINI.md` | Context injection and pre-compression checkpoint |
| Qoder | Portable wrapper and `QODER.md` | Explicit wrapper invocation; no undocumented native hook claim |
| DeepSeek | Portable wrapper and `DEEPSEEK.md` | Explicit wrapper invocation; no undocumented native hook claim |

Native hooks are an optimization. Canonical `.ai/` state remains readable without any provider runtime.
