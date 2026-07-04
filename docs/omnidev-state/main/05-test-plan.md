# 05 — Test Plan（Compact）

---
branch: main
last_updated: 2026-07-04
ref: 02-plan.md · tests/
---

## Coverage Matrix

| Feature | 模块测试 | 集成测试 | E2E/交付 |
|---------|----------|----------|----------|
| F1 Agent Loop | `internal/agent/*_test.go` | `tests/agent_loop_test.go` | T17 贪吃蛇 |
| F2 Tools | `internal/tools/*_test.go` | dispatcher 工具链 | — |
| F3 Permissions | `internal/permissions/` | `tests/*permission*` | TUI 弹窗 |
| F4 Session | `internal/session/*_test.go` | SaveActive/resume | — |
| F5 LLM | `internal/llm/*_test.go` | Mock provider | — |
| F6 TUI | `internal/tui/*_test.go` | scroll/completion | T30 截图 |
| F7 Config | `internal/config/*_test.go` | 分层优先级 | — |
| F8 Guard | `guard` tests | legacy scan | T29 |
| F9 Dispatcher | `dispatcher_*_test.go` | `tests/dispatcher_test.go` | 并行 resume |
| F10 Acceptance | `acceptance_*_test.go` | e2e acceptance | — |
| F11 Skills/MCP | `skills/`, `mcp/` tests | 启动注册 | — |
| F12 Platform | `memory/`, `observability/`, `platform_test.go` | intent_recognition | — |

---

## F1 Agent Loop

| TC-ID | Type | Input | Expected | Mock |
|-------|------|-------|----------|------|
| TC-F1-01 | Happy | 单轮 chat | finish_reason=stop | Mock LLM |
| TC-F1-02 | Happy | tool_call 往返 | session 含 tool 结果 | Mock LLM |
| TC-F1-03 | Input | 权限拒绝 | 连续拒绝终止 | perm deny |
| TC-F1-04 | Dep-Fail | LLM 超时 | 重试/backoff | stream |

## F9 Dispatcher

| TC-ID | Type | Input | Expected | Mock |
|-------|------|-------|----------|------|
| TC-F9-01 | Happy | 多任务 DAG | 并行完成 | Mock LLM plan |
| TC-F9-02 | Happy | checkpoint 中断 | resume 剩余任务 | cp.json |
| TC-F9-03 | Err | 依赖失败 | 下游 skipped | — |

## F12 Platform Runtime

| TC-ID | Type | Input | Expected | Mock |
|-------|------|-------|----------|------|
| TC-F12-01 | Happy | 天气/能力问询 | IntentChat | classifier |
| TC-F12-02 | Happy | 代码修改指令 | IntentCodeMod | funnel |
| TC-F12-03 | Happy | task queue WAL | Load 恢复 pending | temp dir |

> 完整用例见 `go test ./...`；REG 模块 = Go package path。
