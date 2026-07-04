# 04 — Design Index

---
branch: main
last_updated: 2026-07-04
design_split: false
features: 12
ref: 01-blueprint.md · 需求文档.md §1.2
---

> OmniDev Phase 2 设计索引。本仓库为 **Greenfield 自研 Agent**，设计已沉淀于 `01-blueprint.md`；此处按 **Feature ID** 供 `02-plan.md` / `05-test-plan.md` 追溯。

## Feature 一览

| ID | 名称 | 需求域 | 主要 outputs | 关联 Task |
|----|------|--------|--------------|-----------|
| F1 | Agent Loop | §1.2-1 | `internal/agent/loop.go`, `pipeline.go` | T5,T11,T47 |
| F2 | 工具系统 | §1.2-2 | `internal/tools/` | T8–T10,T24,T31,T32 |
| F3 | 权限控制 | §1.2-3 | `internal/permissions/` | T3 |
| F4 | 会话管理 | §1.2-5 | `internal/session/` | T2,T28,T37 |
| F5 | LLM 抽象 | §1.2-4 | `internal/llm/`, `internal/stream/` | T4,T6,T7,T15 |
| F6 | TUI 界面 | §2.1 | `internal/tui/` | T12,T13,T23–T25,T39–T41 |
| F7 | 配置管理 | §1.2-7 | `internal/config/` | T1,T14 |
| F8 | Legacy Guard | §6.3 / v2.0 | `internal/agent/guard.go` | T18,T26 |
| F9 | 并行调度 | v2.0 §7 | `dispatcher.go`, `checkpoint.go`, `taskqueue.go` | T19–T21,T27,T46 |
| F10 | 验收门控 | v1.5 | `internal/agent/acceptance.go` | T22,T33 |
| F11 | Skills/MCP | v2.1 | `internal/skills/`, `internal/mcp/` | T36 |
| F12 | 平台运行时 | 架构演进 | `memory/`, `observability/`, `intent_*` | T34,T35,T38,T43–T45 |

## 跨切面

- **Headless**：`cmd/omnidev-agent/headless.go`（F1+F6 子集）→ T38
- **Runlog**：`internal/runlog/`（可观测，非需求八域）→ T34
- **Deliverables 验证**：`deliverables/` → T17,T30

## 依赖方向（不变）

`TUI(F6) → Agent(F1) → LLM(F5)/Tools(F2)/Perm(F3)/Session(F4) → Config(F7)`
