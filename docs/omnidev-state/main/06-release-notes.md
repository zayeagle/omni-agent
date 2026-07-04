# 06 — Release Notes

---
branch: main
last_updated: 2026-07-04
version: 0.1.0-platform
test_report_ref: 05-test-report.md
deploy_status: local-install
---

## v0.1.0-platform（2026-07-04）

Phase 7 平台运行时完成：记忆层、可观测性、任务队列持久化、Pipeline 阶段解耦。

### 新增

- `internal/memory/` — episodic 存储 + 项目关键词索引
- `internal/observability/` — audit JSONL、trace spans、运行时 metrics
- `internal/agent/taskqueue.go` — 队列持久化与 Dispatcher 集成
- `internal/agent/pipeline.go` — 阶段化 Pipeline（理解 → 需求 → 计划 → 执行）

### 变更

- 意图分类器加固（`intent_signals.go`, `classifier.go`）
- 配置扩展：`internal/config/platform.go`

### 测试

- `go test ./...` 全部通过（见 [05-test-report.md](05-test-report.md)）

---

## v0.0.6-engineering（2026-07-03）

- tview 双后端（Ctrl+T 切换）
- WSL/IDE 终端尺寸适配
- CI：`.github/workflows/ci.yml` + `build/build.sh`

## v0.0.5-extension（2026-07-01）

- Acceptance 验收管道
- Skills + MCP stdio
- Headless 模式 `-p` / `--yolo`
- Runlog、context slim、token funnel

## v0.0.4-cursor-parity（2026-06-29）

- 任务计划审阅、变更 +N/-M 面板
- Legacy Guard 四步流程
- Checkpoint rollback `/checkpoint`
- Git 工具、rg 优先 search

## v0.0.3-v2.0（2026-06-27）

- ProjectAwarenessGuard
- TaskDispatcher + SubAgent 并行
- Checkpoint 断点续传

## v0.0.1-mvp（2026-06-27）

- TUI Agent Loop
- OpenAI / DeepSeek / Mock LLM
- 工具集 + 权限弹窗
- 贪吃蛇 E2E 交付物

---

## Deployment

| 方式 | 说明 |
|------|------|
| Windows 安装 | `scripts/install.ps1` → `%USERPROFILE%\.local\bin\omnidev-agent.exe` |
| 全局配置 | `%USERPROFILE%\.omnidev-agent\config.json` |
| 运行日志 | `%LOCALAPPDATA%\omnidev-agent\logs\` |
| CWD 产物 | `.ai_history/sessions/`, `checkpoints/`, `memory/`, `audit/` |

### 运行

```powershell
omnidev-agent          # TUI
omnidev-agent -p "..."  # headless
```

---

## 未纳入范围

- 对外 HTTP/gRPC Agent API（架构决策：刻意排除）
- Prometheus 远程导出（候选见 `02-plan.md` 后续项）
