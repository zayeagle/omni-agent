# AI 协作开发规范（omnidev-agent）

> **适用范围**：使用 Cursor、Codex、Claude Code 等外部助手**开发 omnidev-agent 本项目**时遵循。  
> **功能规格**：以 `docs/需求文档.md` 为权威来源；架构蓝图见 `docs/omnidev-state/main/01-blueprint.md`。

---

## 1. 平台入口（三端对齐）

| 平台 | 自动加载的规范文件 | 说明 |
|------|-------------------|------|
| **Cursor** | `.cursor/rules/*.mdc` | `alwaysApply` + 按 glob 的 Go/测试规则 |
| **Codex** | `AGENTS.md` + `rules/omnidev-dev.codex.md` | 根目录 `AGENTS.md` 为 Codex 默认项目说明 |
| **Claude Code** | `CLAUDE.md` | 与 `AGENTS.md` 保持同步的强制规则摘要 |

人类可读完整版：**本文档**。修改规范时优先改本文，再同步各平台入口文件中的摘要。

---

## 2. 存储目录（两套，禁止混淆）

| 目录 | 用途 | 谁写入 |
|------|------|--------|
| `.ai_history/logs/` | 开发 omnidev-agent 期间，外部助手的协作对话与工具记录 | Cursor / Codex / Claude Code **每 turn 结束前追加** |
| `.ai_history/sessions/` | omnidev-agent **程序运行时**（TUI / ` -p`）的会话快照 | 程序自动 `Save` / `Export` |

- **禁止**把运行时 TUI 会话写入 `logs/`。
- **禁止**把外部协作记录写入 `sessions/`（除非人工归档副本）。
- Checkpoint：`.ai_history/checkpoints/`（程序运行时）。

---

## 3. 协作日志（外部助手强制）

每轮对话结束前，**追加**写入当日文件（不覆盖历史行）：

- JSONL：`.ai_history/logs/YYYYMMDD-session.jsonl`  
  字段：`timestamp`、`role`、`content`、可选 `tool_calls`
- Markdown：`.ai_history/logs/YYYYMMDD-session.md`（人类可读摘要）

内容须含：用户原文、助手回复要点、工具调用清单、关键决策。  
对应需求文档 §3.4 / §4.1-b。

---

## 4. 核心开发红线

### 4.1 必须自研的模块

以下逻辑**禁止**依赖 LangChain、LlamaIndex、AutoGen 等 Agent 框架：

1. Agent Loop（多轮推理调度）
2. 工具系统（定义、解析、执行、结果回传）
3. 权限控制（分级确认与拒绝分支）
4. 会话管理（上下文与持久化）

**允许**第三方：LLM SDK、tview/Bubbletea/Lipgloss、HTTP、测试库等。

### 4.2 禁止 Fork 式交付

可参考开源项目思路，不得以他人 Agent 项目为基底修改后提交。

### 4.3 权限模型（v1.3 / v1.5，与实现一致）

| 自动执行 | TUI 弹窗确认 |
|----------|-------------|
| 读文件、目录浏览、代码检索、文件匹配 | **写文件、编辑文件**、Shell、删除 |

Headless `-p` 默认拒绝需确认操作（`--yolo` 可放开）。

### 4.4 LLM 与超时

- Provider：OpenAI、DeepSeek、Anthropic；OpenAI 兼容网关支持 `compat_mode: strict`。
- Config 字段：`Provider`、`BaseURL`、`APIKey`、`Model`、`MaxTokens`、`Temperature`、`timeout`。
- **`timeout: 0`（默认）= 无限等待** HTTP 响应；`sub_agent_timeout: 0` = SubAgent 无墙钟上限。
- 需要上限时在 `~/.omnidev-agent/config.json` 或 `.omnidev-agent.json` 显式设置秒数。

---

## 5. Go 代码规范（本仓库）

### 5.1 目录与包

```
cmd/omnidev-agent/     # 入口
internal/agent/        # Agent Loop、Dispatcher、Guard、Acceptance
internal/tools/        # 内置工具
internal/llm/          # 多 Provider 抽象
internal/permissions/  # 权限分级
internal/session/      # 会话持久化
internal/tui/          # 双后端 TUI（默认 tview；Bubbletea 为 legacy alt-screen）
internal/config/       # 分层配置
tests/                 # 集成测试
```

- 新代码放 `internal/`，避免在根目录散落逻辑。
- 保持与相邻文件一致的风格、命名与错误处理方式。

### 5.2 修改原则

- **最小 diff**：只改任务相关代码，不顺手重构无关模块。
- **不 over-engineer**：不为单行逻辑抽 helper；不为极低概率边界写复杂 fallback。
- **注释**：仅解释非显而易见的业务/协议细节；代码应自解释。
- **测试**：`go test ./...` 须通过；有意义的行为变更补测试，不堆砌断言显而易见的用例。

### 5.3 Agent 相关约定

- 工具 `Level()` 与 `permissions` 包一致；Guard 的 `IsDestructive` 按工具名判断。
- Checkpoint 持久化失败须 `logRun`，禁止静默 `_ = Save`。
- 流式 LLM 走 `internal/stream` 重试；网络错误默认持续重试直至成功或用户取消。
- 敏感路径：`internal/tools/pathguard.go`（`.env`、密钥、`.omnidev-agent` 配置等）。

### 5.4 TUI

- Agent 与 TUI 经 `tea.Msg` 通道通信（驱动无关；默认 tview，Bubbletea 为备选）；勿在 `internal/agent` 中直接操作终端。
- 权限弹窗、计划确认、Checkpoint 冲突在 `internal/tui` 处理；**Ctrl+T** 可在 tview ↔ Bubbletea 间热切换。

---

## 6. Git 与提交

- **未经用户明确要求，不要 `git commit` / `git push`。**
- 不修改 git config；不使用 `--force`、`-i` 交互命令。
- 提交信息用完整句子，说明「为什么」。

---

## 7. 文档与配置

| 文档 | 用途 |
|------|------|
| `docs/需求文档.md` | 功能与验收规格 |
| `docs/configuration-guide.md` | 配置项详解 |
| `docs/omnidev-state/` | OmniDev `/od` 工作流状态（与运行时无关） |
| `deliverables/demo_screenshot/` | TUI 验证截图（非业务代码） |

新增用户可见行为时，同步更新需求文档或 configuration-guide 相关章节。

---

## 8. 验收自检清单

开发助手在声称任务完成前，应确认：

- [ ] `go build ./cmd/omnidev-agent` 成功
- [ ] `go test ./...` 全绿
- [ ] 未引入 Agent 框架依赖
- [ ] 权限变更与 `docs/需求文档.md` §2.3–§2.4 一致
- [ ] 本轮协作日志已追加至 `.ai_history/logs/`
- [ ] 未向 `sessions/` 写入协作记录

---

## 变更记录

| 日期 | 说明 |
|------|------|
| 2026-07-03 | 初版：三端规范统一、权限 v1.5、LLM 无限等待默认、协作日志强制 |
