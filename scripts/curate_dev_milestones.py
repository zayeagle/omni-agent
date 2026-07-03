#!/usr/bin/env python3
"""Curate key omnidev-agent dev sessions into DEV-MILESTONES.{md,jsonl}."""

from __future__ import annotations

import json
import re
import sys
from dataclasses import dataclass
from datetime import datetime
from pathlib import Path

PHASES = [
    ("req-organize", "1. 整理需求", "需求文档定稿、协作日志规范、权限模型、目录约定"),
    ("req-analyze", "2. 分析需求", "Phase 0 评估、缺口对标、稳定性评审、运行效果说明"),
    ("task-split", "3. 拆分任务", "Blueprint、原子任务拆解、Pre-Dev Scope"),
    ("task-schedule", "4. 任务排期", "Group 1–5 并行组、依赖拓扑、关键路径"),
    ("dev-implement", "5. 任务开发", "Group 1–5 实现、Phase4 缺口、上下文/会话/工具"),
    ("test-verify", "6. 测试验证", "集成测试、验收循环、贪吃蛇交付、日志诊断"),
    ("deploy-verify", "7. 部署与验证", "make deploy、全局配置、install.ps1、三平台"),
    ("req-iterate", "8. 需求迭代", "TUI/验收/超时/权限/滚动复制等后续演进"),
]

PHASE_PATTERNS: list[tuple[str, list[str]]] = [
    ("req-organize", [
        r"深入分析 docs.*需求文档", r"深入了解.*需求文档", r"\.ai_history/logs",
        r"协作.*日志", r"CLAUDE\.md|AGENTS\.md", r"权限模型", r"完善整个的需求",
        r"logs.*sessions", r"写文件和编辑文件.*需求文档", r"rule.*cursor.*codex",
    ]),
    ("req-analyze", [
        r"Phase 0", r"需求文档深度解析", r"缺口.*Cursor", r"/od re.*综合评定",
        r"对标 Cursor", r"分析代码是否完善", r"最终效果", r"怎么运行的",
        r"深入总结当前agent", r"上下文占用", r"熟悉当前项目",
    ]),
    ("task-split", [
        r"Phase 1.*Blueprint", r"01-blueprint", r"架构蓝图", r"Phase 2.*Plan",
        r"02-plan", r"任务拆解", r"17 个原子任务", r"Pre-Development Scope",
        r"Group 1.*基础设施",
    ]),
    ("task-schedule", [
        r"5 个并行组", r"关键路径", r"Group [1-5]", r"依赖拓扑", r"T1.*T17",
        r"用户发起需求.*处理逻辑",
    ]),
    ("dev-implement", [
        r"Group [1-5].*完成", r"Agent Loop", r"feat: Group", r"Phase4",
        r"T21|T22|T23", r"skill.*mcp", r"会话.*恢复", r"LoadActive",
        r"search_code.*rg", r"先搜再读", r"P0/P1", r"write_file path",
        r"sub_agent", r"上下文", r"禁止.*丢.*上下文",
    ]),
    ("test-verify", [
        r"验收", r"acceptance", r"贪吃蛇|snake", r"go test", r"13 个测试",
        r"死循环", r"单元测试验收", r"分析日志", r"任务完成.*勾选",
        r"子任务.*失败", r"context deadline",
    ]),
    ("deploy-verify", [
        r"make deploy", r"install\.ps1", r"install-once", r"全局.*配置",
        r"windows.*linux.*mac", r"二进制.*存放", r"go build failed",
        r"snake\.exe", r"推送.*远程",
    ]),
    ("req-iterate", [
        r"滚动", r"复制", r"鼠标", r"To-dos|todos", r"循环次数",
        r"max_turns|timeout.*0", r"统一滚动", r"任务列表重复",
        r"动态效果", r"整合.*会话", r"过滤|里程碑",
    ]),
]


@dataclass
class Pick:
    phase: str
    entry: dict
    score: float
    reason: str


def phase_match(content: str) -> list[tuple[str, int]]:
    hits = []
    for phase_id, patterns in PHASE_PATTERNS:
        n = sum(1 for p in patterns if re.search(p, content, re.I | re.DOTALL))
        if n:
            hits.append((phase_id, n))
    return hits


def score_entry(o: dict) -> list[Pick]:
    c = o.get("content", "") or ""
    role = o.get("role", "")
    picks = []
    for phase_id, n in phase_match(c):
        score = n * (2 if role == "assistant" else 1.5)
        if len(c) > 500:
            score += 1
        if o.get("tool_calls"):
            score += 0.5
        picks.append(Pick(phase_id, o, score, f"matched {n} keywords"))
    return picks


def parse_ts(ts: str) -> float:
    try:
        return datetime.fromisoformat(ts.replace("Z", "+00:00")).timestamp()
    except ValueError:
        return 0.0


def summarize(content: str, max_len: int = 280) -> str:
    text = re.sub(r"\s+", " ", content.strip())
    if len(text) <= max_len:
        return text
    return text[: max_len - 1] + "…"


def main() -> int:
    logs_dir = Path(sys.argv[1] if len(sys.argv) > 1 else ".ai_history/logs")
    all_entries: list[dict] = []
    for fp in sorted(logs_dir.glob("*-session.jsonl")):
        if fp.name.startswith("DEV-"):
            continue
        for line in fp.open(encoding="utf-8"):
            if line.strip():
                o = json.loads(line)
                o["_source_file"] = fp.name
                all_entries.append(o)
    all_entries.sort(key=lambda o: parse_ts(o.get("timestamp", "")))

    by_phase: dict[str, list[Pick]] = {p[0]: [] for p in PHASES}
    seen_fp: set[str] = set()
    for o in all_entries:
        for pick in score_entry(o):
            fp = json.dumps(
                {
                    "role": o["role"],
                    "ts": o.get("timestamp"),
                    "start": (o.get("content") or "")[:200],
                },
                ensure_ascii=False,
            )
            if fp in seen_fp:
                continue
            by_phase[pick.phase].append(pick)
            seen_fp.add(fp)

    # keep top N per phase, sorted by time within phase
    curated: list[dict] = []
    md_lines = [
        "# omnidev-agent 开发关键会话索引",
        "",
        "> 从 `.ai_history/logs/` 全量协作日志中提炼，覆盖：整理需求 → 分析 → 拆分 → 排期 → 开发 → 测试 → 部署 → 迭代。",
        "> 完整原文见各日 `YYYYMMDD-session.{jsonl,md}`。",
        "",
        "## 流程总览",
        "",
        "```mermaid",
        "flowchart LR",
        "  A[整理需求] --> B[分析需求]",
        "  B --> C[拆分任务]",
        "  C --> D[任务排期]",
        "  D --> E[任务开发]",
        "  E --> F[测试验证]",
        "  F --> G[部署验证]",
        "  G --> H[需求迭代]",
        "  H -.-> B",
        "```",
        "",
    ]

    phase_meta = {p[0]: p for p in PHASES}
    for phase_id, title, desc in PHASES:
        picks = sorted(by_phase[phase_id], key=lambda p: parse_ts(p.entry.get("timestamp", "")))
        # dedupe similar, keep best score per day+role prefix
        filtered: list[Pick] = []
        used_keys: set[str] = set()
        for p in sorted(picks, key=lambda x: -x.score):
            e = p.entry
            key = (e.get("timestamp", "")[:10], e["role"], summarize(e.get("content", ""), 80))
            if key in used_keys:
                continue
            used_keys.add(key)
            filtered.append(p)
        filtered.sort(key=lambda p: parse_ts(p.entry.get("timestamp", "")))
        # cap per phase
        cap = {"req-organize": 8, "req-analyze": 8, "task-split": 6, "task-schedule": 5,
               "dev-implement": 12, "test-verify": 10, "deploy-verify": 8, "req-iterate": 15}
        filtered = filtered[: cap.get(phase_id, 8)]

        md_lines += [f"## {title}", "", f"*{desc}*", ""]
        if not filtered:
            md_lines += ["_（该阶段关键会话见全量日志）_", ""]
            continue

        turn = 0
        for p in filtered:
            e = p.entry
            turn += 1
            ts = e.get("timestamp", "")
            day_file = e.get("_source_file", "")
            role_label = "用户" if e["role"] == "user" else "助手"
            src = e.get("source", "")
            title_line = summarize(e.get("content", "").splitlines()[0], 70)

            md_lines += [
                f"### {turn}. {title_line}",
                "",
                f"- **时间**: `{ts}`",
                f"- **角色**: {role_label}" + (f" ({src})" if src else ""),
                f"- **日志**: `{day_file}`",
            ]
            if e.get("session_file"):
                md_lines.append(f"- **Codex 会话**: `{e.get('session_file')}`")
            md_lines.append("")
            md_lines.append(summarize(e.get("content", ""), 400))
            if e.get("tool_calls"):
                tools = ", ".join(f"`{t}`" for t in e["tool_calls"][:8])
                md_lines += ["", f"**工具/文件**: {tools}"]
            md_lines += ["", "---", ""]

            curated.append({
                "timestamp": ts,
                "phase": phase_id,
                "phase_title": title,
                "role": e["role"],
                "content": e.get("content", ""),
                "tool_calls": e.get("tool_calls"),
                "source": e.get("source"),
                "source_file": day_file,
                "session_file": e.get("session_file"),
                "session_id": e.get("session_id"),
            })

    md_path = logs_dir / "DEV-MILESTONES.md"
    jsonl_path = logs_dir / "DEV-MILESTONES.jsonl"
    md_path.write_text("\n".join(md_lines).rstrip() + "\n", encoding="utf-8")
    with jsonl_path.open("w", encoding="utf-8") as f:
        for o in curated:
            f.write(json.dumps(o, ensure_ascii=False) + "\n")

    print(f"Wrote {len(curated)} curated entries")
    print(f"  {md_path}")
    print(f"  {jsonl_path}")
    for phase_id, title, _ in PHASES:
        n = sum(1 for c in curated if c["phase"] == phase_id)
        print(f"  {title}: {n}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
