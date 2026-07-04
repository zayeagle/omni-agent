# Codex — omnidev-agent 开发规范

> Codex 在项目根目录自动读取 `AGENTS.md`；本文件为补充细则。  
> 完整版：`docs/ai-dev-conventions.md`

## 强制

1. **协作日志**：每 turn 结束前追加 `.ai_history/logs/YYYYMMDD-session.jsonl` 与 `.md`（勿写 `sessions/`）。
2. **自研核心**：Agent Loop、工具、权限、会话 — 禁止 Agent 框架。
3. **权限**：写/编辑/Shell/删除需确认；读/检索自动执行。
4. **LLM 超时**：默认 `timeout: 0` 无限等待；勿在 `Resolved()` 回填 120s。
5. **Git**：未经用户明确要求不 commit/push。

## Go

- 代码在 `internal/`；agent 层不依赖具体 TUI 驱动（默认 tview）
- 改完运行 `go test ./...`
- 最小 diff，遵循邻文件风格

## 参考

- 功能需求：`docs/需求文档.md`
- 配置说明：`docs/configuration-guide.md`
