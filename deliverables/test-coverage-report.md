# omnidev-agent 测试覆盖报告

> 生成时间：2026-07-03  
> 依据：`docs/需求文档.md` §4.2 测试覆盖强制要求

---

## 1. 执行摘要

| 指标 | 数值 |
|------|------|
| 测试文件数 | 117 个 `*_test.go` |
| 全仓语句覆盖率 | **42.6%** |
| 测试命令 | `go test ./... -count=1 -coverprofile=deliverables/cover.out -covermode=atomic` |
| 原始 profile | [`deliverables/cover.out`](cover.out) |
| 通过包 | 14 / 15（含 `tests` 集成包） |
| 失败包 | `internal/tui`（3 个布局用例，见 §5） |

---

## 2. §4.2 强制场景覆盖对照

需求文档要求以下五类场景**必须**有测试覆盖。当前均已覆盖。

### 2.1 Agent 主循环完整流转与多轮推理分支

| 测试 | 位置 | 说明 |
|------|------|------|
| `TestAgentLoopFullCycle` | `tests/agent_loop_test.go` | Mock LLM 多轮：工具调用 → 结果回传 → 最终文本回复 |
| `TestAgentLoopMaxTurns` | `tests/agent_loop_test.go` | 达到 `maxTurns` 后循环终止 |
| `TestAgentLoopToolCallsWithoutContent` | `tests/agent_loop_test.go` | 无 content 的 assistant+tool 消息配对 |
| `TestAcceptanceE2E` 等 | `internal/agent/acceptance_e2e_test.go` | 验收门控端到端 |
| `TestDispatcherSimpleDecomposition` 等 | `tests/dispatcher_test.go` | 多子任务调度与并行 DAG |
| `TestLoopBudget` / `TestLoopLLMError` 等 | `internal/agent/loop_*_test.go` | 预算、LLM 错误分支 |

### 2.2 工具调用发起及工具结果回传模型的完整链路

| 测试 | 位置 | 说明 |
|------|------|------|
| `TestAgentLoopFullCycle` | `tests/agent_loop_test.go` | `read_file` 调用与 tool 消息写入会话 |
| `TestAgentLoopToolCallsWithoutContent` | `tests/agent_loop_test.go` | OpenAI 兼容 tool_calls 格式 |
| `TestToolCallRepair` | `internal/agent/tool_call_repair_test.go` | 空参/损坏 JSON 修复 |
| `TestWriteGuard` | `internal/agent/write_guard_test.go` | `write_file` 缺参拦截 |
| `TestSalvageWriteFileArgs` | `internal/tools/args_salvage_test.go` | 参数 salvage |
| `TestSharedTaskContext` | `internal/agent/shared_task_context_test.go` | 子任务共享读缓存与工具结果 |

### 2.3 高危操作权限确认及用户拒绝后的分支处理

| 测试 | 位置 | 说明 |
|------|------|------|
| `TestDangerousToolApprovalFlow` | `tests/permissions_test.go` | 用户批准后继续执行 |
| `TestDangerousToolDenyFlow` | `tests/permissions_test.go` | 用户拒绝后返回错误、不执行 |
| `TestSafeToolNoApproval` | `tests/permissions_test.go` | 只读工具无需确认 |
| `TestHeadlessDeniesDangerousOps` | `tests/security_test.go` | headless 模式默认拒绝高危操作 |
| `TestPermissionPrompt` | `internal/tui/permission_test.go` | TUI 权限弹窗逻辑 |
| `TestChecker` 系列 | `internal/permissions/permissions_test.go` | 权限级别判定 |

### 2.4 多层级配置读取与优先级合并逻辑

| 测试 | 位置 | 说明 |
|------|------|------|
| `TestConfigLayeredMerge` | `tests/config_test.go` | 默认 → 文件 → 环境变量 → CLI 合并 |
| `TestConfigEnvOverride` | `tests/config_test.go` | 环境变量覆盖 |
| `TestConfigCLIOverride` | `tests/config_test.go` | CLI 标志最高优先级 |
| `TestConfigDefaults` | `tests/config_test.go` | 默认值（含 `timeout: 0` 无限等待） |
| `TestConfigMustMatchProvider` | `tests/config_test.go` | Provider 与配置一致性 |
| `TestTurnsLimitConfig` 等 | `internal/config/*_test.go` | 轮次上限、重试、超时、上下文等子配置 |

### 2.5 Mock LLM 模拟模型返回的兼容适配场景

| 测试 | 位置 | 说明 |
|------|------|------|
| `TestMockProviderChat` | `tests/mock_llm_test.go` | 顺序返回预设 Response |
| `TestMockProviderStream` | `tests/mock_llm_test.go` | 流式 chunk 输出 |
| `TestMockProviderReset` | `tests/mock_llm_test.go` | 索引重置 |
| `TestOpenAI*` / `TestGateway*` 等 | `internal/llm/*_test.go` | Chat Completions / 网关解析 |
| `TestSSEParse` | `internal/llm/sse_parse_test.go` | SSE 流解析 |
| 广泛引用 | `tests/`、`internal/agent/*_test.go` | 多数集成测试通过 `llm.NewMockProvider` 驱动 |

**结论：§4.2 五项强制场景均已具备对应测试用例，满足交付文档要求。**

---

## 3. 各包语句覆盖率

```
go test ./... -count=1 -coverprofile=deliverables/cover.out -covermode=atomic
go tool cover -func=deliverables/cover.out
```

| 包 | 覆盖率 | 备注 |
|----|--------|------|
| `cmd/omnidev-agent` | 0.0% | 入口/TUI 启动，无单测 |
| `internal/agent` | 48.2% | 核心 Agent 逻辑 |
| `internal/commands` | 80.0% | |
| `internal/config` | 48.3% | |
| `internal/llm` | 39.4% | |
| `internal/mcp` | 5.8% | MCP 客户端轻覆盖 |
| `internal/permissions` | 25.9% | |
| `internal/runlog` | 61.0% | |
| `internal/session` | 53.7% | |
| `internal/skills` | 68.3% | |
| `internal/stream` | 36.5% | |
| `internal/tools` | 39.9% | |
| `internal/tui` | 18.3% | 3 个布局测试失败（§5） |
| `internal/tui/components` | 49.6% | |
| `internal/version` | 57.1% | |
| `tests` | — | 集成测试包，无被测语句 |
| **合计** | **42.6%** | |

### 覆盖率缺口（优先关注）

| 区域 | 当前 | 说明 |
|------|------|------|
| `internal/agent/loop.go` | ~15.8% | 主循环体大、分支多，依赖 Mock LLM 集成测试间接覆盖 |
| `cmd/omnidev-agent` | 0% | `main` / headless / TUI 启动未单测 |
| `internal/mcp` | 5.8% | 需 mock 外部 MCP 服务 |
| `internal/tui/update.go` 等 | 0% | TUI Update 路径（tview + Bubbletea 双后端）主要靠手工/TUI 测试 |

---

## 4. 测试文件分布

| 目录 | 文件数（约） |
|------|-------------|
| `internal/agent/` | 45 |
| `internal/tui/` + `components/` | 28 |
| `internal/config/` | 9 |
| `internal/llm/` | 7 |
| `internal/tools/` | 8 |
| `tests/` | 12 |
| 其他 `internal/*` | 8 |
| **合计** | **117** |

---

## 5. 已知失败用例

`internal/tui` 包 3 个布局测试未通过（与终端 24 行高度及滚动后 footer hint 行数有关）：

```
--- FAIL: TestViewLineCount_ExactlyTerminalHeight
    layout_test.go:43: after scroll: view uses 23 lines, want exactly 24
--- FAIL: TestScrollOnlyAffectsMiddleRegion
    layout_test.go:78: chrome changed after scroll (footer 出现 scroll hint)
--- FAIL: TestEmptySession_HasFixedMiddleBand
    layout_test.go:100: empty view lines=23 want 24
```

其余包（含 `tests` 集成、`internal/agent`、`internal/llm`）全部通过。

复现：

```bash
go test ./internal/tui -count=1 -v -run 'TestViewLineCount|TestScrollOnly|TestEmptySession'
```

---

## 6. 复现与更新

```bash
# 全量测试 + 覆盖率
go test ./... -count=1 -coverprofile=deliverables/cover.out -covermode=atomic

# 汇总
go tool cover -func=deliverables/cover.out | tail -1

# HTML 报告（可选）
go tool cover -html=deliverables/cover.out -o deliverables/cover.html
```

---

## 7. 维护说明

- 本报告随 `deliverables/cover.out` 一并存放，便于验收审计。
- 生成前已修复 `internal/llm/llm.go` 文件头 UTF-8 BOM 导致的编译失败。
- 若需 `go test ./...` 全绿，需修复 §5 中 TUI 布局测试与 footer scroll hint 的行高契约。
