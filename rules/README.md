# AI 协作规范入口

本目录与根目录文件为 **Cursor / Codex / Claude Code** 三端对齐的项目规范。

| 平台 | 加载路径 |
|------|----------|
| **Cursor** | `.cursor/rules/*.mdc` |
| **Codex** | `AGENTS.md` + `rules/omnidev-dev.codex.md` |
| **Claude Code** | `CLAUDE.md` |

**完整规范（单一事实来源）**：[`docs/ai-dev-conventions.md`](../docs/ai-dev-conventions.md)

修改规范时请先更新 `docs/ai-dev-conventions.md`，再同步 `AGENTS.md`、`CLAUDE.md` 摘要与各平台 rule 文件。
