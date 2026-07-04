# OmniDev State — 文档生命周期索引

> 本目录为 **OmniDev ([`/od` skill](https://github.com/zayeagle/omnidev-kit))** 工作流的项目状态根。  
> **本 Agent 从 0→1 全程按 `/od` Phase 0–5 开发**；全局文件在此，分支产物在 `[branch]/`（当前：`main/`）。

---

## 工具与追溯

| 资源 | 链接 |
|------|------|
| **OmniDev Kit**（skill / rules 仓库） | https://github.com/zayeagle/omnidev-kit |
| 协作日志（开发期） | [`.ai_history/logs/README.md`](../../.ai_history/logs/README.md) |
| Phase 检查点 | [`.ai_history/logs/OD-LIFECYCLE.jsonl`](../../.ai_history/logs/OD-LIFECYCLE.jsonl) |
| 会话索引 | [`.ai_history/logs/DEV-MILESTONES.md`](../../.ai_history/logs/DEV-MILESTONES.md) |
| 静默学习日志 | [`evolution-log.jsonl`](evolution-log.jsonl) |

---

## OmniDev Phase ↔ 产出物（B.3 合规）

| OmniDev Phase | 名称 | 状态文件 | 本项目 |
|---------------|------|----------|--------|
| **0** | Assessment | `00-project-context.md` | ✅ |
| **1** | Blueprint | `[branch]/01-blueprint.md` | ✅ |
| **2** | Design & Plan | `[branch]/02-plan.md`, `04-design.md`, `05-test-plan.md` | ✅（`design_split: false`，无 `features/*.md`） |
| **3** | Development | `[branch]/03-progress.md` | ✅ T1–T47 |
| **4** | Testing | `[branch]/05-test-report.md` | ✅ `go test ./...` |
| **5** | Deploy | `[branch]/06-release-notes.md` | ✅ 本地安装 + CI |

**横切（B.3 / B.6 / B.13 / B.16）**

| 文件 | 用途 | 状态 |
|------|------|------|
| `session-log.md` | `/od re` 会话恢复（YAML frontmatter） | ✅ |
| `user-preferences.md` | 项目约束与交互偏好 | ✅ |
| `config.json` | `/od` 运行时配置 | ✅ |
| `metrics.json` | 阶段/任务事件与 token 估算 | ✅ |
| `evolution-log.jsonl` | 静默学习（C.1） | ✅ |
| `stash/` | `/od st` 暂存目录 | ✅（空） |

---

## 目录结构

```
docs/omnidev-state/
├── README.md                 ← 本文件
├── 00-project-context.md     ← Phase 0
├── config.json
├── metrics.json
├── evolution-log.jsonl
├── user-preferences.md
├── stash/                    ← /od st
└── main/
    ├── 01-blueprint.md       ← Phase 1
    ├── 02-plan.md            ← Phase 2（含 Handoff Checklist）
    ├── 04-design.md
    ├── 05-test-plan.md
    ├── 03-progress.md        ← Phase 3
    ├── 05-test-report.md     ← Phase 4
    ├── 06-release-notes.md   ← Phase 5
    └── session-log.md
```

---

## Agent 开发生命周期（0→1）

```mermaid
flowchart LR
  subgraph od [OmniDev Phases]
    P0[Phase 0 评估]
    P1[Phase 1 蓝图]
    P2[Phase 2 规划]
    P3[Phase 3 开发]
    P4[Phase 4 测试]
    P5[Phase 5 发布]
  end
  subgraph product [产品演进 P2-P7]
    MVP[MVP T1-17]
    V2[v2.0 T18-20]
    CUR[Cursor对标 T21-32]
    EXT[扩展 T33-38]
    ENG[工程化 T39-42]
    PLAT[平台 T43-47]
  end
  P0 --> P1 --> P2 --> P3 --> P4 --> P5
  P3 --> MVP --> V2 --> CUR --> EXT --> ENG --> PLAT
```

| 产品阶段 | Tasks | 里程碑 | 日志日 |
|----------|-------|--------|--------|
| P2 MVP | T1–T17 | TUI Agent + 贪吃蛇 E2E | 06-26 |
| P3 v2.0 | T18–T20 | Guard + Dispatcher | 06-26~27 |
| P4 对标 | T21–T32 | Cursor 级计划/变更/Legacy | 06-27~29 |
| P5 扩展 | T33–T38 | Acceptance、Skills/MCP、headless | 06-29~07-01 |
| P6 工程化 | T39–T42 | tview 双后端、CI | 07-03 |
| P7 平台 | T43–T47 | 记忆、可观测、队列、Pipeline | 07-04 |

---

## 完整性自检（/od B.3）

| 检查项 | 结果 |
|--------|------|
| Phase 0–5 各至少一份 state 产出 | ✅ |
| `02-plan` ↔ `04-design` ↔ `05-test-plan` 追溯矩阵 | ✅ 见 `02-plan.md` |
| `03-progress` 覆盖 T1–T47 | ✅ |
| `05-test-report` 引用 test plan | ✅ |
| `06-release-notes` 引用 test report | ✅ |
| `session-log` YAML 可独立解析 | ✅ |
| 协作日志与 state 交叉引用 | ✅ `DEV-MILESTONES.md` + 日级 bridge |
| CHANGE_LOG HTML 注释已移除 | ✅ 改 git + session-log 追溯 |

---

## 恢复与扩展

- **新会话**：`/od re` → `session-log.md` YAML + `03-progress.md` 末段
- **新功能**：`04-design` 增 Feature → `05-test-plan` 增 TC → `02-plan` 增 Task（T48+）→ Phase 3
- **变更历史**：git log + `.ai_history/logs/`（精简 jsonl/md）
- **协作日志链**：`20260626 → 20260627 → 20260629 → 20260630 → 20260701 → 20260703 → 20260704`
