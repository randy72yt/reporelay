<div align="center">
  <img src="assets/reporelay.svg" alt="RepoRelay" width="640">
</div>

> **更快完成开发，减少重复工作，节省 Token 和 AI 使用成本。**
>
> 在 Codex、Claude Code、Qoder、DeepSeek、Gemini 等 AI 编程 Agent 之间进行低 Token、Git 原生的任务交接。

RepoRelay 让人工或自动编排器切换 AI 工具时，不必再次支付完整的上下文成本。新的 Agent 读取仓库内精简、最新、可审计的状态，而不是重新扫描整个项目或复制上一次聊天记录。

RepoRelay 实现 **AI Workspace Protocol v0.2**，规范化保存 `.ai/` 中的项目知识、任务、Session、Checkpoint、验证结果和交接记录。

[English](README.md) | [中文](README.zh-CN.md)

## 为什么 Agent 自动化之后仍然需要它？

自动化解决的是**下一个由谁执行**；RepoRelay 解决的是**下一个 Agent 需要知道什么**。

- 不同厂商、运行环境、聊天记录和上下文窗口仍然彼此隔离。
- 自动 Agent 仍可能重复探索、丢失决策或继续传播未经验证的结果。
- 仓库内状态不依赖某个模型、开发者或编排平台。
- 结构化 Task、Checkpoint、验证、阻塞项和下一步使执行可恢复、可审计。

如果项目永远位于一个能够永久、低成本保存完整上下文的编排平台中，RepoRelay 的增益可能有限。只要工作会跨工具、会话、开发者、CI 或编排系统，它就有明确价值。

## 能得到什么？

- 减少重复发送仓库上下文和项目说明。
- 切换 AI 时直接恢复当前任务、最近交接和相关文件。
- 根据能力和 Token 价格选择适合当前任务的 AI。
- Git 记录代码变化，RepoRelay 记录原因、验证结果和下一步。
- 正常使用仍然是自然语言对话，生命周期命令由 Agent Hook 自动处理。

RepoRelay 是串行交接层，不是并行多 Agent 调度器。人工或外部编排器决定谁工作，RepoRelay 保存两次执行之间的连续状态。

## 安装

macOS 或 Linux：

```bash
curl -fsSL https://raw.githubusercontent.com/randy72yt/reporelay/main/scripts/install.sh | sh
```

Homebrew：

```bash
brew install randy72yt/reporelay/reporelay
```

Windows PowerShell：

```powershell
irm https://raw.githubusercontent.com/randy72yt/reporelay/main/scripts/install.ps1 | iex
```

也可以使用 Go 1.24 或更高版本从源码安装：

```bash
git clone https://github.com/randy72yt/reporelay.git
cd reporelay
go install ./cmd/reporelay
```

## 初始化

在已有项目根目录运行：

```bash
reporelay init
```

初始化菜单必须选择至少一个 Provider。输入一个编号表示单选，输入 `1,2` 这样的逗号分隔编号表示多选。以后可以随时添加或停用：

```bash
reporelay provider add deepseek
reporelay provider disable qoder
reporelay provider list
```

RepoRelay 会同时安装该 Provider 当前可用的最佳集成：

| Provider | 集成方式 |
|---|---|
| Codex | 项目 Hooks、Skill 和 `AGENTS.md` |
| Claude Code | 项目生命周期 Hooks 和 `CLAUDE.md` |
| Gemini CLI | 项目生命周期 Hooks 和 `GEMINI.md` |
| Qoder | 通用包装器和 `QODER.md` |
| DeepSeek | 通用包装器和 `DEEPSEEK.md` |

对于没有稳定公开 Hook API 的工具，RepoRelay 明确使用包装器降级，不会宣称不存在的原生集成。

## 日常使用

1. 像平常一样和 AI 讨论需求，探索阶段不需要 Task。
2. 需求明确后说：**“生成一份 RepoRelay Task 给我 review，暂时不要执行。”**
3. 检查目标、范围、验收标准和验证计划。
4. 确认后说：**“Task 通过，开始执行。”**
5. Agent 自动创建 Task、启动 Session、执行、验证并写入交接。
6. 换工具后说：**“读取当前 RepoRelay 状态，继续这个项目。”**

### 示例对话：如何切换 AI 工具

切换工具时不需要重新解释项目。只需在同一个仓库中打开下一个 AI，让它先读取 RepoRelay，再交代下一项工作。

```text
① 先使用 Codex

你：读取当前 RepoRelay 状态，然后和我讨论并完成下一项工作。
    执行前先生成 Task 给我 review。

Codex：[读取项目状态、讨论需求、展示 Task，并在你确认后执行]

你：记录工作结果并准备交接，我要切换到 DeepSeek。

Codex：[结束当前 Session，记录改动、验证结果、遗留风险和建议的下一步]

                         ↓ 在同一个仓库中打开 DeepSeek

② 在 DeepSeek 中继续

你：读取当前 RepoRelay 状态和最新交接。Review Codex 完成的工作，
    然后继续处理交接中建议的下一步。

DeepSeek：[载入 Codex 的工作结果，处理下一步并记录本次结果]

你：记录工作结果并准备交接，我要切换到 Qoder。

                         ↓ 在同一个仓库中打开 Qoder

③ 在 Qoder 中继续

你：读取当前 RepoRelay 状态和最新交接，从 DeepSeek 停止的位置继续。
    执行前先生成 Task 给我 review。

Qoder：[载入最新状态并继续，不要求你重新介绍仓库或复述之前的对话]
```

这里的产品名称只是示例。你可以按任意顺序在两个或更多 AI 工具之间切换，也不需要提前声明完整的使用顺序。正常使用时，开发者无需手动执行 `reporelay context`、`reporelay start` 或 `reporelay finish`。

## 核心命令

| 命令 | 用途 |
|---|---|
| `reporelay context` | 生成当前任务的最小上下文 |
| `reporelay start` | 开始唯一活跃 Session |
| `reporelay checkpoint` | 在压缩或中断前保存进度 |
| `reporelay finish` | 完成 Session 并生成交接 |
| `reporelay recover` | 恢复并安全结束中断的 Session |
| `reporelay check` | 校验结构和生命周期 |

外部编排器使用机器接口：

```bash
reporelay context --json
reporelay status --json
reporelay next --json
reporelay events --jsonl
```

## 文档

- [架构](docs/architecture.md)
- [正式 v0.2 协议](docs/protocol-v0.2.md)
- [安装指南](INSTALL.md)
- [工作流程](docs/workflow.md)
- [Roadmap](ROADMAP.md)
- [贡献指南](CONTRIBUTING.md)
- [安全策略](SECURITY.md)

## License

MIT
