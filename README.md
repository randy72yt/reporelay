# RepoRelay

> **Build faster. Repeat less. Spend fewer tokens.**
>
> Token-efficient, Git-native handoffs between Codex, Claude Code, Qwen, DeepSeek, Gemini, and other AI coding agents.

**RepoRelay helps humans and automated agents switch AI coding tools without paying the context cost again.** It gives the incoming agent a small, current, repository-owned handoff instead of requiring another full repository scan or a copy of the previous chat. The human or an external orchestrator may choose the next agent; RepoRelay preserves the state between them.

RepoRelay implements **AI Workspace Protocol v0.2**, the versioned file and session format under `.ai/`.

[English](#english) | [中文](#中文)

## English

### What is RepoRelay?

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
Qwen evaluates an architecture change
```

AI Workspace Protocol v0.2 is intentionally serial: only one session may be active at a time.

### Why It Still Matters When Agents Are Automated

Automation decides **who runs next**. RepoRelay answers **what the next agent needs to know**.

- Agent runtimes, vendors, chat histories, and context windows remain separate.
- Autonomous agents can still repeat discovery, lose decisions, or hand off an unverified result.
- Repository-local state survives provider changes, expired chats, orchestration products, and individual developers.
- Structured tasks, validation, blockers, and next actions make automated runs auditable and recoverable.

If one orchestrator owns every agent, retains complete durable memory, and is inexpensive to keep forever, RepoRelay may add little. It is most valuable when work crosses tools, sessions, people, CI jobs, or orchestration systems.

### What You Gain

- **Lower AI cost:** avoid repeatedly sending the same repository context and project explanation.
- **Faster handoffs:** switch from Codex to DeepSeek, Qwen, Claude, Gemini, or another tool without rebuilding context from scratch.
- **Smaller prompts:** load the current task, latest handoff, and relevant references instead of the entire project history.
- **Use the right tool for the price:** route each task to the AI whose capability and token cost best fit the work.
- Keep decisions, unfinished work, validation, and next actions from disappearing with chat history.
- Let the AI maintain task and handoff records automatically instead of adding project-management work for developers.
- Resume work from a concise current-state summary rather than reading every historical document.

The normal user experience remains conversational. RepoRelay commands are an implementation mechanism for the AI, not a daily checklist for the developer.

### When to Use RepoRelay

RepoRelay is a good fit when a project lasts across multiple AI sessions, may switch between two or more AI tools, or needs auditable decisions and handoffs. It is especially useful for ongoing product development, maintenance, testing, review, and research.

RepoRelay is usually unnecessary for a one-off question or a tiny change completed in one conversation. It is not a parallel multi-agent orchestrator and does not compete with one; it can provide a portable handoff layer underneath one.

### Core Principles

- The repository is the source of truth; chat history is disposable.
- Current state is separate from historical records.
- Provider and role are separate; any AI may perform any role.
- Startup context is minimal and task-focused.
- RepoRelay records intent and handoff; Git records exact code changes.
- RepoRelay never commits, pushes, resets, or edits application source automatically.

### Recommended Provider Practices

Recommendations balance result quality, context size, and token cost. They are not capability restrictions.

| Provider | Recommended use |
|---|---|
| OpenAI Codex | Requirement analysis, implementation, bug fixing, refactoring, and engineering execution |
| Qwen | Architecture design, technical planning, and solution evaluation |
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

### Install Once

Requirements: Go 1.24 or newer and Git.

Build and install from the cloned repository:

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

RepoRelay displays a required selection menu. Enter one number for a single provider or several comma-separated numbers for multiple providers:

```text
Select one or more AI providers for this project:
  1. OpenAI Codex   requirements and engineering execution
  2. Qwen           architecture and technical planning
  3. DeepSeek       testing, debugging, and risk validation
  4. Claude         review, maintainability, and documentation
  5. Gemini         research and solution comparison
Enter one or more numbers separated by commas: 1,2
```

The selection only describes the tools used now. Add or re-enable one later with `reporelay provider add <id>`, disable one with `reporelay provider disable <id>`, and inspect the current selection with `reporelay provider list`. Automation and CI may skip the menu with repeatable `--provider` flags.

After initialization, ask the first AI to inspect the project and prepare the initial RepoRelay project summary for your review. You do not need to edit YAML manually.

### Daily Use: Just Talk to the AI

1. Discuss the requirement normally. No Task or Session is required while the idea is still exploratory.
2. When the requirement is clear, tell the AI: **“Draft a RepoRelay task for my review. Do not execute it yet.”**
3. Review the task in the conversation and request changes if needed.
4. Tell the AI: **“Approved. Execute this task.”**
5. The AI automatically creates the Task, starts the Session, performs and validates the work, then finishes the Session and writes the handoff.
6. When switching tools, tell the next AI: **“Read the current RepoRelay context and continue the project.”**

Example conversation:

```text
You: I want to add rate limiting to the login endpoint. Let's discuss the approach first.

Codex: [discusses requirements and trade-offs]

You: Draft a RepoRelay task for my review. Do not execute it yet.

Codex: [shows objective, scope, acceptance criteria, risks, and planned validation]

You: Approved. Execute this task.

Codex: [automatically records the task, starts the session, works, validates,
        finishes the session, and reports the result]
```

If you later open DeepSeek:

```text
You: Read the current RepoRelay context and independently validate the last task.
```

DeepSeek loads the current status and latest handoff automatically. The developer does not manually run `reporelay context`, `reporelay start`, or `reporelay finish` during normal use.

### Commands Used by AI Tools

| Command | Purpose |
|---|---|
| `reporelay init` | Install complete v0.2 project memory and selected adapters |
| `reporelay context` | Generate minimal task-focused startup context |
| `reporelay start` | Begin the project's only active session |
| `reporelay finish` | Finalize a session and generate the handoff |
| `reporelay check` | Validate structure, state, references, and lifecycle |

Additional utilities:

```bash
reporelay status
reporelay doctor
reporelay provider add custom --instruction-file CUSTOM.md
reporelay provider disable custom
reporelay provider list
reporelay migrate --dry-run
```

These commands remain documented for automation, troubleshooting, CI, and manual fallback. Provider adapters instruct capable AI tools to run them automatically.

### Project Memory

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
└── history/sessions/
```

Every incoming AI normally needs only `reporelay context` plus the files referenced by its task. Older sessions and unrelated decisions are loaded only on demand.

### Migration

RepoRelay detects v0.1 projects and migrates them without deleting legacy memory:

```bash
reporelay migrate --dry-run
reporelay migrate
```

Legacy files are preserved under `.ai/legacy-v0.1/` for review.

### Development

```bash
make check
make build
```

The automated suite covers initialization, strict validation, single-session enforcement, Codex-to-DeepSeek handoff, provider management, and non-destructive migration. CI targets macOS, Linux, and Windows; the CLI also supports WSL through the Linux build.

### Documentation

- [Formal v0.2 protocol](docs/protocol-v0.2.md)
- [Installation guide](INSTALL.md)
- [Workflow](docs/workflow.md)
- [Architecture decisions](docs/adr/)
- [Changelog](CHANGELOG.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## 中文

> **更快完成开发，减少重复工作，节省 Token 和 AI 使用成本。**
>
> RepoRelay 通过人工选择和调度合适的 AI，并使用低上下文交接，让多个 AI 工具高效、经济地协作。

**RepoRelay 创建的核心目的，就是让多 AI 软件开发更高效、更省钱。** 你根据任务质量和成本选择合适的 AI，RepoRelay 只向它提供当前状态及与任务相关的上下文，并把工作结果留给下一个工具。这能减少重复遍历仓库、重复解释项目、超长 Prompt 和无效 Token 消耗。

### RepoRelay 是什么？

RepoRelay 是一个基于 Git、与模型厂商无关的串行 AI 工程交接工具，实现了 AI Workspace Protocol v0.2。它让人工或外部自动化系统把不同任务交给合适的 AI，同时保持协作高效、聚焦并控制成本。不同 AI 无需共享聊天记录、无需重新遍历整个仓库，也能继续同一个软件项目。

RepoRelay 在 `.ai/` 中保存稳定的项目知识、当前状态、任务、决策和 Session 交接。一个 AI 完成当前工作并留下结构化记录，另一个 AI 稍后从最小上下文继续。

由人或外部自动化系统决定每个任务交给哪个 AI；RepoRelay 负责保存两次运行之间的连续状态。协议 v0.2 同一时间只允许一个活跃 Session，不负责多 Agent 并行调度。

### Agent 已经自动化了，为什么还需要它？

自动化解决的是**下一个由谁执行**，RepoRelay 解决的是**下一个 Agent 需要知道什么**。

- 不同厂商、运行环境、聊天记录和上下文窗口仍然彼此隔离。
- 自动 Agent 仍可能重复探索仓库、丢失设计决策，或者把未经验证的结果继续传递。
- 仓库内的状态不依赖某个模型、开发者或编排平台，迁移后仍能读取。
- 结构化的 Task、验证结果、阻塞项和下一步使自动执行可审计、可恢复。

如果一个编排平台能够永久、低成本地保存全部上下文，而且项目永远不离开它，RepoRelay 的增益可能有限。只要工作会跨工具、跨会话、跨开发者、跨 CI 或跨编排系统，它仍然有明确价值。

### 使用后能得到什么？

- **降低 AI 成本：** 不再反复发送相同的仓库上下文和项目说明。
- **加快 AI 交接：** 从 Codex 切换到 DeepSeek、Qwen、Claude、Gemini 或其他工具时，不需要从头重建上下文。
- **缩短 Prompt：** 默认只加载当前任务、最近交接和相关引用，而不是全部项目历史。
- **按性价比选择工具：** 根据任务难度、模型能力和 Token 价格，把工作交给更合适的 AI。
- 需求决策、未完成内容、验证结果和下一步不会随着聊天结束而消失。
- Task、Session 和交接记录由 AI 自动维护，不给开发者增加项目管理工作。
- 后续 AI 从精简的当前状态继续，而不是阅读全部历史。

RepoRelay 的正常使用方式仍然是自然语言对话。CLI 命令是 AI 在后台执行协议的机制，不是开发者每天需要完成的操作清单。

### 适用场景

如果项目会跨越多个 AI 会话、可能在两个或更多 AI 工具之间切换，或者需要保存可追溯的决策和交接记录，适合使用 RepoRelay。持续产品开发、维护、测试、评审和研究都是典型场景。

如果只是一次问答，或一个对话中就能完成的极小修改，通常不需要 RepoRelay。RepoRelay 不是并行多 Agent 调度器，但可以作为编排器下面可移植的交接层。

### 核心原则

- 仓库是事实来源，聊天记录是临时信息。
- 当前状态和历史记录分离。
- Provider 与角色分离，任何 AI 都能承担任何角色。
- 默认只加载与当前任务有关的最小上下文。
- RepoRelay 记录原因、结果和下一步，Git 记录具体代码变化。
- RepoRelay 不会自动提交、推送、重置或修改业务代码。

### 推荐分工

以下建议兼顾结果质量、上下文长度和 Token 成本，不是能力限制：

| Provider | 推荐使用范围 |
|---|---|
| OpenAI Codex | 需求分析、代码实现、Bug 修复、重构和工程执行 |
| Qwen | 架构设计、技术规划和方案评估 |
| DeepSeek | 测试设计、问题定位、边界分析和风险验证 |
| Claude | 代码评审、可维护性分析、文档整理和质量检查 |
| Gemini | 外部资料研究、技术调研、方案比较和信息总结 |

项目只需启用实际使用的 Provider。每次 Session 独立指定本次角色，因此 DeepSeek 也可以做开发，Codex 也可以做测试或评审。

### 一次性安装

```bash
git clone https://github.com/randy72yt/reporelay.git
cd reporelay
go install ./cmd/reporelay

cd your-project
reporelay init
```

初始化时 RepoRelay 会显示必选菜单。输入一个编号表示单选，输入逗号分隔的多个编号表示多选。例如只使用 Codex 和 Qwen，就输入 `1,2`。

这不是永久选择。以后可以使用：

```bash
reporelay provider add deepseek      # 新增或重新启用
reporelay provider disable qwen      # 停用但保留 Adapter
reporelay provider list              # 查看当前配置
```

初始化后，可以让第一个 AI 检查项目并生成项目摘要供你确认，不需要手工编辑 YAML。

### 日常使用：直接和 AI 对话

1. 先像平常一样讨论需求。需求仍在探索时，不需要 Task 或 Session。
2. 需求明确后告诉 AI：**“生成一份 RepoRelay Task 给我 review，暂时不要执行。”**
3. 在对话中检查目标、范围、验收标准、风险和验证计划。
4. 确认后告诉 AI：**“Task 通过，开始执行。”**
5. AI 自动创建 Task、启动 Session、执行和验证工作，并在结束时自动写入交接。
6. 切换工具后，只需告诉新的 AI：**“读取当前 RepoRelay 状态，继续这个项目。”**

开发者在日常使用中不需要手工运行 `reporelay context`、`reporelay start` 或 `reporelay finish`。这些命令由支持终端操作的 AI 自动执行。

如果 AI 工具无法执行命令，它仍可以读取 `.ai/STATUS.yaml` 和 `.ai/HANDOFF.md`，按照相同协议手工维护状态。

### AI 在后台使用的核心命令

| 命令 | 用途 |
|---|---|
| `reporelay init` | 初始化完整项目记忆和选定的 Provider Adapter |
| `reporelay context` | 生成当前任务的最小启动上下文 |
| `reporelay start` | 开始唯一的活跃 Session |
| `reporelay finish` | 完成 Session 并生成交接 |
| `reporelay check` | 校验结构、状态、引用和生命周期 |

这些命令主要用于 AI 自动化、CI、故障排查和不支持自动执行时的降级操作。

正式设计和更多说明：

- [v0.2 正式协议](docs/protocol-v0.2.md)
- [安装指南](INSTALL.md)
- [工作流程](docs/workflow.md)
- [贡献指南](CONTRIBUTING.md)
- [安全策略](SECURITY.md)

## License

MIT
