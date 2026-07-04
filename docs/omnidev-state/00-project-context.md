# 00 — Project Context

---
last_updated: 2026-07-04
project_type: greenfield
classification: backend-only
branch: main
od_phase: complete
od_workflow: https://github.com/zayeagle/omnidev-kit
od_skill: /od
---

## Stack & Layers

- **Development workflow**: [OmniDev Kit](https://github.com/zayeagle/omnidev-kit) `/od` skill — Phase 0–5 state in `docs/omnidev-state/`；协作日志 `.ai_history/logs/`
- **Type**: Greenfield（从零构建 TUI 终端编码 Agent）
- **Classification**: backend-only（无 Web 前端）
- **Language**: Go 1.24.5
- **TUI**: [tview](https://github.com/rivo/tview) 默认；可选 Bubbletea 双后端（Ctrl+T 热切换，T40）
- **Entry**: `cmd/omnidev-agent/main.go`（TUI / headless `-p`）
- **Internal**: agent, tools, llm, permissions, session, config, tui, memory, observability, skills, mcp, runlog, stream

## Dependency Topology

- **Storage**: 无数据库；会话 → `.ai_history/sessions/`；checkpoint → `.ai_history/checkpoints/`；记忆 → `./memory/`；审计 → `./audit/`
- **LLM**: OpenAI / DeepSeek（Chat Completions）+ Anthropic（Messages API）
- **Third-Party**: 禁止 LangChain 等 Agent 框架；LLM SDK + tview/Bubbletea 可用

## Stability Level

- **standard** — 单机 TUI Agent，无 HA 要求

## Domain Knowledge

- 需求文档 v1.0–v2.1；对标 Cursor Agent / Claude Code / Codex CLI
- 四核心自研：Agent Loop、工具系统、权限、会话管理
- **协作日志**：开发本项目时外部助手 turn 结束追加 `.ai_history/logs/YYYYMMDD-session.{jsonl,md}`（≠ 运行时 `sessions/`）
- **权限 (v1.3)**：读/检索自动；写/编/Shell/删除需 TUI 确认
- **上下文 (v1.3)**：120K 窗口，≥95% 触发 LLM 摘要（`context.go`）
- **Legacy Guard (v2.0)**：修改既有项目前四步理解；Greenfield 跳过
- **Pipeline (v2.1)**：理解 → 需求 → 计划确认 → Dispatcher（Checkpoint + Rollback）
- **平台运行时 (P7)**：`internal/memory/`  episodic + 关键词索引；`internal/observability/` audit/trace/metrics；`taskqueue` 持久化；`pipeline_stages` 阶段解耦

## MCP Services

- 运行时 MCP stdio（F11）；开发期无强制 MCP 依赖

## Architecture Decisions

- Agent ↔ TUI：`tea.Msg` 异步消息协议（tview 经 cmd pump 复用同一 Update 图；Bubbletea 走原生事件循环）；LLM Stream 逐 chunk 渲染
- SubAgent：`subAgent=true` 跳过管道，max 4 并行，`sub_agent_timeout: 0` = 无墙钟上限
- 安装：`scripts/install.ps1` → `%USERPROFILE%\.local\bin\`；全局配置 `~/.omnidev-agent/config.json`
- CWD 相对运行时产物：`sessions/`、`checkpoints/`、`memory/`、`audit/`、`deliverables/`
