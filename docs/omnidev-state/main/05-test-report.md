# 05 — Test Report

---
branch: main
last_updated: 2026-07-04
test_run: 2026-07-04
gate: pass
ref: 05-test-plan.md
commit: 9ecdc08
---

## Summary

| 指标 | 结果 |
|------|------|
| 命令 | `go test ./...` |
| 状态 | **PASS** |
| 阻塞失败 | 0 |
| 门禁 | 可进入 Phase 5 |

## Feature 测试结果

| Feature | TC 覆盖 | 单元/集成 | 结果 |
|---------|---------|-----------|------|
| F1 Agent Loop | TC-F1-01~04 | `internal/agent/*`, `tests/agent_loop_test.go` | ✅ |
| F2 Tools | TC-F2-* | `internal/tools/*_test.go` | ✅ |
| F3 Permissions | — | permissions + TUI 测试 | ✅ |
| F4 Session | — | `internal/session/*_test.go` | ✅ |
| F5 LLM | TC-F5-01 | `internal/llm/*_test.go` | ✅ |
| F6 TUI | TC-F6-* | `internal/tui/*_test.go` | ✅ |
| F7 Config | TC-F7-* | `internal/config/*_test.go` | ✅ |
| F8 Guard | TC-F8-* | guard tests | ✅ |
| F9 Dispatcher | TC-F9-01~02 | `dispatcher_*`, `tests/dispatcher_test.go` | ✅ |
| F10 Acceptance | TC-F10-* | `acceptance_*_test.go` | ✅ |
| F11 Skills/MCP | — | `skills/`, `mcp/` tests | ✅ |
| F12 Platform | TC-F12-01~03 | `memory/`, `observability/`, intent tests | ✅ |

## E2E / 交付物

| 项 | 路径 | 结果 |
|----|------|------|
| 贪吃蛇 demo | `deliverables/demo_snakes/` | ✅ T17 |
| 截图清单 | `deliverables/demo_screenshot/` | ✅ T30 |

## CI

- GitHub Actions: `.github/workflows/ci.yml` — `go test ./...` on push/PR

## 已知缺口（非阻塞）

- 无浏览器 E2E（TUI 手动验证为主）
- 对外 HTTP/gRPC API 刻意未纳入范围
