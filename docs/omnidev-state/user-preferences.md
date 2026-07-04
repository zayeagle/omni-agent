---
last_updated: 2026-07-04
---

## 项目约束 (Project Constraints)
- ai_history_log: `.ai_history/logs/` 为 `/od` 生命周期可选归档；勿与 omnidev-agent 运行时快照 `.ai_history/sessions/` 混淆。
- omnidev_agent_sessions: omnidev-agent 程序自身 TUI/headless 历史会话 → `.ai_history/sessions/{id}.json|.md`，由程序自动 Save/Export，不写入 logs/。
- permission_model: 文件读取/搜索自动执行；文件写入/编辑/删除、Shell/系统级命令需弹窗确认（需求 v1.2）

## 交互偏好
- language: 中文回复
- log_format: JSONL + Markdown 双轨（可选归档时手维护）
- llm_provider: 默认支持 OpenAI + DeepSeek（OpenAI 协议兼容），通过 BaseURL 区分
