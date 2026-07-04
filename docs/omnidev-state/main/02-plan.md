# 02 — Task Plan

---
branch: main
last_updated: 2026-07-04
omnidev_phase: 7-platform-runtime
od_planning: complete
complexity: L
total_tasks: 47
parallel_groups: 12
critical_path: T1 → T6 → T11 → T13 → T14 → T18 → T19 → T21 → T33 → T40 → T43
design_ref: 04-design.md
test_ref: 05-test-plan.md
blueprint_ref: 01-blueprint.md
trace_index:
  - .ai_history/logs/DEV-MILESTONES.md
  - session-log.md
benchmark: Cursor Agent + 需求文档 v1.3/v2.0
---

## YAML 元数据

| 字段 | 含义 |
|------|------|
| `branch` | 本计划所属 Git 分支 |
| `last_updated` | 文档最后同步日期 |
| `omnidev_phase` | **本项目演进阶段**（0 评估 → 7 平台运行时），不是 OmniDev 工作流里的「Phase 2 规划」 |
| `od_planning` | OmniDev `/od` Phase 2（设计+规划）是否完成：`complete` |
| `complexity` | 体量：S/M/L/XL（本项目 L） |
| `total_tasks` | 原子任务总数 T1–T47 |
| `parallel_groups` | 可并行任务组数量 |
| `critical_path` | 从 0→1 的最长依赖链（决定最短交付时间） |
| `design_ref` / `test_ref` | 关联设计索引与测试计划（/od 追溯要求） |
| `trace_index` | 历史决策与协作日志入口 |

---

## 快速导航

| 意图 | 章节 |
|------|------|
| Feature ↔ Task 映射 | [追溯矩阵](#追溯矩阵) · [04-design.md](04-design.md) |
| 测试用例 ID | [05-test-plan.md](05-test-plan.md) |
| T1 起全量任务 | [任务清单](#任务清单) |
| 0→1 时间线 | [演进阶段](#演进阶段-0→1) |

---

## Feature 目录

> 完整说明见 [04-design.md](04-design.md)。每条任务必须带 `feature: Fx`。

| ID | 名称 | 需求 |
|----|------|------|
| F1 | Agent Loop | 需求 §1.2-1 |
| F2 | 工具系统 | §1.2-2 |
| F3 | 权限控制 | §1.2-3 |
| F4 | 会话管理 | §1.2-5 |
| F5 | LLM 抽象 | §1.2-4 |
| F6 | TUI | §2.1 |
| F7 | 配置 | §1.2-7 |
| F8 | Legacy Guard | §6.3 |
| F9 | 并行调度 | v2.0 §7 |
| F10 | 验收门控 | v1.5 |
| F11 | Skills/MCP | v2.1 |
| F12 | 平台运行时 | 架构演进 2026-07 |

---

## 追溯矩阵

### Task Group ↔ Feature ↔ TC

| Group | Phase | Tasks | Features | 代表 TC |
|-------|-------|-------|----------|---------|
| G1 | 2 | T1–T5 | F7,F4,F3,F5,F1 | TC-F7-*, TC-F1-* |
| G2 | 2 | T6–T10 | F5,F2 | TC-F5-01, TC-F2-* |
| G3 | 2 | T11–T12 | F1,F6 | TC-F1-01~04 |
| G4 | 2 | T13–T15 | F6,F1,F5 | TC-F6-* |
| G5 | 2 | T16–T17 | 全栈 | TC-F1-*, E2E 贪吃蛇 |
| G6 | 3 | T18–T20 | F8,F9 | TC-F8-*, TC-F9-* |
| G7 | 4 | T21–T25 | F9,F10,F6,F2 | TC-F9-01, TC-F6-* |
| G8 | 4 | T26–T32 | F8,F9,F2,F4 | TC-F8-*, TC-F9-02 |
| G9 | 5 | T33–T38 | F10,F1,F11,F4,F6 | TC-F10-*, TC-F12-* |
| G10 | 6 | T39–T42 | F6,F7 | CI `go test ./...` |
| G11 | 7 | T43–T47 | F12,F1,F9 | TC-F12-01~03 |

---

## 演进阶段（0→1）

| 阶段 | 日期 | Tasks | 目标 | 状态 |
|------|------|-------|------|------|
| P0 评估 | 06-26 | — | 需求、`00-project-context.md` | ✅ |
| P1 蓝图 | 06-26 | — | `01-blueprint.md` | ✅ |
| P2 MVP | 06-26~27 | T1–T17 | 可运行 TUI Agent | ✅ |
| P3 v2.0 | 06-26~27 | T18–T20 | Guard + SubAgent | ✅ |
| P4 对标 | 06-27~29 | T21–T32 | Cursor 级体验补齐 | ✅ |
| P5 扩展 | 06-29~07-01 | T33–T38 | 验收/Skills/MCP/headless | ✅ |
| P6 工程化 | 07-01~03 | T39–T42 | tview/CI | ✅ |
| P7 平台 | 07-04 | T43–T47 | 记忆/审计/队列/管道 | ✅ |

```mermaid
flowchart LR
  P0[P0 评估] --> P2[P2 MVP T1-17]
  P2 --> P3[P3 T18-20]
  P3 --> P4[P4 T21-32]
  P4 --> P5[P5 T33-38]
  P5 --> P6[P6 T39-42]
  P6 --> P7[P7 T43-47]
```

**MVP 关键路径**：`T1 → T6 → T11 → T13 → T14 → T16`

---

## 任务清单

> 格式（/od Phase 2）：`**Tid** [layer] 标题 · feature: Fx · outputs: ... · depends: ...`

### G1 — 基础设施（并行）

- [x] **T1** [config] 配置分层加载 · feature: F7 · outputs: `internal/config/layers.go` · depends: —
- [x] **T2** [session] Session 增强 + MD 导出 · feature: F4 · outputs: `internal/session/session.go`, `store.go` · depends: —
- [x] **T3** [permissions] TUI 弹窗确认 · feature: F3 · outputs: `internal/permissions/prompt.go` · depends: —
- [x] **T4** [stream] 流式解析 + 超时重试 · feature: F5 · outputs: `internal/stream/stream.go` · depends: —
- [x] **T5** [agent] TUI 通信协议 · feature: F1 · outputs: `internal/agent/messages.go` · depends: —

### G2 — LLM + 工具（depends: G1）

- [x] **T6** [llm] OpenAI + DeepSeek Provider · feature: F5 · outputs: `internal/llm/openai.go`, `deepseek.go` · depends: T1,T4
- [x] **T7** [llm] Mock Provider · feature: F5 · outputs: `internal/llm/mock.go` · depends: T4
- [x] **T8** [tools] 只读工具集 · feature: F2 · outputs: `internal/tools/read.go` 等 · depends: T3
- [x] **T9** [tools] 写入工具集 · feature: F2 · outputs: `internal/tools/write.go` · depends: T3
- [x] **T10** [tools] 高危工具集 · feature: F2 · outputs: `internal/tools/shell.go`, `delete.go` · depends: T3

### G3 — Agent Loop + TUI 组件（depends: G2）

- [x] **T11** [agent] Agent Loop 主循环 · feature: F1 · outputs: `internal/agent/loop.go` · depends: T5–T10
- [x] **T12** [tui] 样式与子组件 · feature: F6 · outputs: `internal/tui/components/`, `styles.go` · depends: T5

### G4 — 整合与入口（depends: G3）

- [x] **T13** [tui] Update/View 全链路 · feature: F6 · outputs: `internal/tui/update.go`, `render.go` · depends: T11,T12
- [x] **T14** [cmd] main 装配线 · feature: F7 · outputs: `cmd/omnidev-agent/main.go` · depends: T1,T6,T11,T13
- [x] **T15** [llm] 结构化计划解析 · feature: F5 · outputs: `internal/llm/structured_plan.go` · depends: T6

### G5 — 测试与验证（depends: G4）

- [x] **T16** [tests] 集成测试套件 · feature: F1 · outputs: `tests/` · depends: T7,T11,T14 · tc: TC-F1-01~04
- [x] **T17** [deliverables] 贪吃蛇 E2E 验证 · feature: F1,F6 · outputs: `deliverables/demo_snakes/` · depends: T14,T16

### G6 — v2.0 增强（depends: G5）

- [x] **T18** [agent] ProjectAwarenessGuard · feature: F8 · outputs: `internal/agent/guard.go` · depends: T11
- [x] **T19** [agent] TaskDispatcher + SubAgent · feature: F9 · outputs: `dispatcher.go`, `checkpoint.go` · depends: T11,T18 · tc: TC-F9-01
- [x] **T20** [cmd+tui+tests] Guard/Dispatcher 组装 · feature: F8,F9 · outputs: `main.go`, TUI 子任务 UI, tests · depends: T18,T19

### G7 — Cursor 对标 · 调度与展示（depends: G6）

- [x] **T21** [agent] 解除 Dispatcher DDD 门禁 · feature: F9 · outputs: `loop.go`, `dispatcher.go` · depends: T18,T19 · tc: TC-F9-01
- [x] **T22** [agent] 显式需求分析阶段 · feature: F10 · outputs: pipeline stage, `pipeline_use_llm_requirements` · depends: T21
- [x] **T23** [agent+tui] 任务计划可审阅 · feature: F6,F9 · outputs: `TaskPlanConfirmMsg`, todolist · depends: T22
- [x] **T24** [tools+tui] 文件变更 +N/-M · feature: F2,F6 · outputs: `components/changes.go` · depends: T9
- [x] **T25** [tui] 变更汇总面板 · feature: F6 · outputs: completion changes section · depends: T24

### G8 — Cursor 对标 · Legacy/工具/验收（depends: G7）

- [x] **T26** [agent] Guard 扫描对齐 §6.3 · feature: F8 · outputs: `guard.go` 四步流程 · depends: T18 · tc: TC-F8-*
- [x] **T27** [agent+tui] Checkpoint Rollback 暴露 · feature: F9 · outputs: `/checkpoint`, rollback API · depends: T19 · tc: TC-F9-02
- [x] **T28** [docs+session] 双目录日志规范 · feature: F4 · outputs: `AGENTS.md`, `ai-dev-conventions.md` · depends: T2
- [x] **T29** [tests] 并行 + 变更集成测试 · feature: F9,F2,F6 · outputs: `tests/dispatcher_*`, tui tests · depends: T21,T24
- [x] **T30** [deliverables] 验证截图清单 · feature: F6 · outputs: `deliverables/demo_screenshot/` · depends: T17
- [x] **T31** [tools] Git status/diff · feature: F2 · outputs: git 工具 · depends: T8
- [x] **T32** [tools] search_code rg 优先 · feature: F2 · outputs: search 增强 · depends: T8

### G9 — 验收与扩展（depends: G8）

- [x] **T33** [agent] Acceptance 验收管道 · feature: F10 · outputs: `acceptance.go` · depends: T22 · tc: TC-F10-*
- [x] **T34** [runlog] 进程级执行日志 · feature: F12 · outputs: `internal/runlog/` · depends: T14
- [x] **T35** [agent] Context slim + token funnel · feature: F1,F12 · outputs: `context_slim.go`, `intent_funnel.go` · depends: T11
- [x] **T36** [skills+mcp] Skills + MCP stdio · feature: F11 · outputs: `internal/skills/`, `internal/mcp/` · depends: T14
- [x] **T37** [agent+session] 会话恢复 + 验证循环 · feature: F4,F9 · outputs: checkpoint snap, `_active.json` · depends: T19,T33 · tc: TC-F9-02
- [x] **T38** [cmd] Headless `-p` + `--yolo` · feature: F1,F6 · outputs: `headless.go` · depends: T14

### G10 — TUI 与 CI（depends: G9）

- [x] **T39** [tui] WSL/IDE 终端适配 · feature: F6 · outputs: `terminal_size_*.go`, `tview_screen_*.go` · depends: T13
- [x] **T40** [tui] tview 双后端 · feature: F6 · outputs: tview backend, Ctrl+T · depends: T39
- [x] **T41** [tui] Completion 滚动 pinned-tail · feature: F6 · outputs: `tview_transcript.go`, scroll tests · depends: T40
- [x] **T42** [build+ci] 交叉编译 + CI · feature: F7 · outputs: `build/build.sh`, `.github/workflows/ci.yml` · depends: T14

### G11 — 平台运行时（depends: G10）

- [x] **T43** [agent] 意图识别加固 · feature: F12 · outputs: `intent_signals.go`, `classifier.go` · depends: T35 · tc: TC-F12-01~02
- [x] **T44** [memory] 记忆层 · feature: F12 · outputs: `internal/memory/` · depends: T11
- [x] **T45** [observability] 审计/trace/metrics · feature: F12 · outputs: `internal/observability/` · depends: T34
- [x] **T46** [agent] 任务队列持久化 · feature: F9,F12 · outputs: `taskqueue.go` · depends: T19 · tc: TC-F12-03
- [x] **T47** [agent] Pipeline 阶段解耦 · feature: F1,F12 · outputs: `pipeline.go`, `pipeline_stages.go` · depends: T21,T43

---

## 任务索引（速查）

| ID | G | Feature | 标题 | 状态 |
|----|---|---------|------|------|
| T1 | G1 | F7 | 配置分层 | ✅ |
| T2 | G1 | F4 | Session | ✅ |
| T3 | G1 | F3 | 权限弹窗 | ✅ |
| T4 | G1 | F5 | Stream 重试 | ✅ |
| T5 | G1 | F1 | 消息协议 | ✅ |
| T6 | G2 | F5 | OpenAI/DeepSeek | ✅ |
| T7 | G2 | F5 | Mock LLM | ✅ |
| T8 | G2 | F2 | 只读工具 | ✅ |
| T9 | G2 | F2 | 写入工具 | ✅ |
| T10 | G2 | F2 | 高危工具 | ✅ |
| T11 | G3 | F1 | Agent Loop | ✅ |
| T12 | G3 | F6 | TUI 组件 | ✅ |
| T13 | G4 | F6 | TUI 整合 | ✅ |
| T14 | G4 | F7 | main | ✅ |
| T15 | G4 | F5 | 结构化计划 | ✅ |
| T16 | G5 | F1 | 集成测试 | ✅ |
| T17 | G5 | F1,F6 | 贪吃蛇 E2E | ✅ |
| T18 | G6 | F8 | Guard | ✅ |
| T19 | G6 | F9 | Dispatcher | ✅ |
| T20 | G6 | F8,F9 | 组装 | ✅ |
| T21–T32 | G7–G8 | F6–F10 | Cursor 对标 | ✅ |
| T33–T38 | G9 | F10–F11 | 验收/扩展 | ✅ |
| T39–T42 | G10 | F6,F7 | TUI/CI | ✅ |
| T43–T47 | G11 | F12 | 平台运行时 | ✅ |

---

## 历史追溯

| 来源 | 用途 |
|------|------|
| `.ai_history/logs/DEV-MILESTONES.md` | 06-26~07-04 关键会话索引 |
| `.ai_history/logs/YYYYMMDD-session.{jsonl,md}` | 精简 AI 协作日志（含 bridge 衔接） |
| git `2397806` | T1–T17 初版计划原文 |
| git `9ecdc08` | Phase 7 T43–T47 落地 |

---

## 后续候选（未编号）

- 向量 embedding 记忆（F12 扩展）
- Prometheus metrics 导出（F12）
- 对外 HTTP/gRPC Agent API（刻意未纳入）
- 计划编辑 UI（F6）

---

## /od Handoff Checklist

- [x] `04-design.md` Feature 索引
- [x] `05-test-plan.md` 表格式 TC
- [x] `02-plan.md` 每条任务含 `feature: Fx`
- [x] Group ↔ Feature ↔ TC 追溯矩阵
- [x] `03-progress.md` Phase 3 进度
- [x] `05-test-report.md` Phase 4 测试报告
- [x] `06-release-notes.md` Phase 5 发布说明
- [x] `docs/omnidev-state/README.md` 生命周期索引
