# AGENTS.md

> **Codex / 通用 Agent 入口** · 完整规范：[`docs/ai-dev-conventions.md`](docs/ai-dev-conventions.md) · 功能规格：[`docs/需求文档.md`](docs/需求文档.md)

## 三端规范入口

| 平台 | 配置文件 |
|------|----------|
| **Cursor** | [`.cursor/rules/`](.cursor/rules/)（`omnidev-core.mdc` 等） |
| **Codex** | 本文件 + [`rules/omnidev-dev.codex.md`](rules/omnidev-dev.codex.md) |
| **Claude Code** | [`CLAUDE.md`](CLAUDE.md) |

索引说明：[`rules/README.md`](rules/README.md)

---

## 项目概述

omnidev-agent — 从零实现最小可用 TUI 终端编码 Agent（Go 1.24.5；默认 [tview](https://github.com/rivo/tview) TUI，可选 Bubbletea alt-screen）。

## 强制规则

### 存储目录（两套，勿混淆）

| 目录 | 用途 | 谁写入 |
|------|------|--------|
| `.ai_history/logs/` | **开发 omnidev-agent 期间**的 `/od` 生命周期归档（JSONL/MD，可选） | 人工或 `/od` 流程手维护 |
| `.ai_history/sessions/` | **omnidev-agent 程序运行时**（TUI / headless `-p`）的历史会话快照 | omnidev-agent 自动 `Save` / `Export` |

- `logs/` ≠ `sessions/`：前者是开发期归档；后者是程序运行时快照。
- **禁止**把 omnidev-agent 运行时 TUI 会话写入 `logs/`。
- **禁止**把外部协作记录写入 `sessions/`（除非人工归档副本）。

### 开发约束

- Agent Loop、工具系统、权限控制、会话管理四个核心模块必须自研，禁止依赖第三方 Agent 框架（LangChain、LlamaIndex、AutoGen 等）
- LLM SDK 和 TUI 库允许使用第三方库
- 完成前须 `go test ./...` 通过；未经用户明确要求不要 `git commit` / `git push`

### 权限模型 (v1.3 / v1.5)

- 自动执行：文件读取、目录浏览、代码检索、文件匹配
- 需弹窗确认：文件写入、文件编辑、Shell 命令执行、系统级命令、删除文件/目录

### LLM 支持

- OpenAI + DeepSeek + Anthropic（DeepSeek/OpenAI 网关走 Chat Completions；Anthropic 走 Messages API）
- Config 结构需含 `Provider`、`BaseURL`、`APIKey`、`Model`、`MaxTokens`、`Temperature`、`timeout` 字段
- **`timeout: 0`（默认）= 无限等待** LLM HTTP 响应；`sub_agent_timeout: 0` = SubAgent 无墙钟上限
