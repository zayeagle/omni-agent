# AI 协作日志 — `/od` 生命周期导航

> **本目录** = 开发 omnidev-agent 时外部助手的协作记录（需求 §3.4）。  
> **≠** 程序运行时快照 → `.ai_history/sessions/`

---

## 快速入口

| 文件 | 用途 |
|------|------|
| [DEV-MILESTONES.md](DEV-MILESTONES.md) | Phase 0–5 代表会话（人类阅读） |
| [OD-LIFECYCLE.jsonl](OD-LIFECYCLE.jsonl) | Phase 检查点（14 条） |
| [DEV-MILESTONES.jsonl](DEV-MILESTONES.jsonl) | 各日精简 session 合并（~128 条） |
| `YYYYMMDD-session.{jsonl,md}` | **唯一保留**的日级会话（已精简 + 日间衔接） |

**State 产出物** → `docs/omnidev-state/`

---

## 日级衔接链（阅读顺序）

```
20260626 → 20260627 → 20260629 → 20260630 → 20260701 → 20260703 → 20260704
```

每个 `*-session.jsonl` 首行 `entry_type: bridge` 含 `continues_from` / `continues_to`，与对应 `.md` 的「衔接」段一致。

| 日期 | 承接 | 本日里程碑 |
|------|------|------------|
| 06-26 | — | /od 评估 · Blueprint · Plan · MVP T1–T17 · Guard/Dispatcher |
| 06-27 | 06-26 | install.ps1 · /od re Cursor 对标 T21–T32 · Skills/MCP |
| 06-29 | 06-27 | 双配置部署 · 会话恢复 · To-dos |
| 06-30 | 06-29 | 验收管道 · runlog · push e586f94 |
| 07-01 | 06-30 | 验收迭代上限 · TUI 滚动 |
| 07-03 | 07-01 | /od re 稳定性 · timeout=0 |
| 07-04 | 07-03 | T43–T47 平台 · /od 文档闭环 · CI · 日志精简 |

---

## JSONL schema

| 字段 | 说明 |
|------|------|
| `timestamp` | ISO8601 |
| `od_phase` | `0`–`5` 或 `bridge` |
| `phase_name` | Assessment / Blueprint / … / Lifecycle |
| `entry_type` | 可选 `bridge`（日间衔接） |
| `continues_from` / `continues_to` | 可选，相邻日 jsonl 文件名 |
| `role` | `user` \| `assistant` \| `meta` |
| `content` | 摘要（≤480 字） |

---

## 维护说明

- **canonical**：`YYYYMMDD-session.jsonl`（含首行 `bridge` 衔接）
- **人类阅读**：同名 `.md` 与 `DEV-MILESTONES.jsonl` 已与 jsonl 同步；新增 turn 时 jsonl/md **成对追加**
- **开发工具**：[OmniDev Kit](https://github.com/zayeagle/omnidev-kit) `/od` skill；state 产出 → `docs/omnidev-state/`
- 全量原文已移除；更早未精简内容可通过 **git log** 找回

---

## `/od` Phase ↔ State

| Phase | State 产出 |
|-------|------------|
| 0 | `00-project-context.md` |
| 1 | `01-blueprint.md` |
| 2 | `02-plan`, `04-design`, `05-test-plan` |
| 3 | `03-progress.md` |
| 4 | `05-test-report.md` |
| 5 | `06-release-notes.md`, CI |

详见 [DEV-MILESTONES.md](DEV-MILESTONES.md)。
