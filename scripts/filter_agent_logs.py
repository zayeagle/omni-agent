#!/usr/bin/env python3
"""Keep omnidev-agent + omnidev-kit (OD skill) entries in .ai_history/logs/."""

from __future__ import annotations

import json
import re
import sys
from datetime import datetime
from pathlib import Path

OTHER_CWD = re.compile(
    r"ksogit\.kingsoft\.net/kdb|kingsoft\.net/kdb/kdb|canal_admin|serweb/kdb|"
    r"sreweb/kdb|/kdb/kdb\b|workdir.*kdb/kdb",
    re.I,
)
AGENT_STRONG = re.compile(
    r"github\.com/zayeagle/omnidev-agent|/omnidev-agent\b|"
    r"internal/(agent|tui|llm|config|session|tools)|cmd/omnidev-agent|"
    r"omnidev-agent v\d|deliverables/snake|snake-game|docs/需求文档",
    re.I,
)
AGENT_WEAK = re.compile(
    r"make deploy|install\.ps1|\.ai_history/|AllCompleteMsg|bubbletea|"
    r"\.omnidev-agent\.json",
    re.I,
)
# omnidev-kit: OD 开发流程 skill，服务于 omnidev-agent 建设
KIT_RELATED = re.compile(
    r"github\.com/zayeagle/omnidev-kit|/omnidev-kit\b|omnidev-kit|OmniDev Kit|"
    r"\b/od\b|/od up|/od re|/od ln|/od gv|/od h\b|skills/od/|"
    r"omnidev-workflow|omnidev-state|platform abstraction|"
    r"SKILL\.md.*od|rules/0\d-omnidev",
    re.I,
)
NOISE = re.compile(
    r"APPROVAL REQUEST|TRANSCRIPT (START|DELTA) END|Reviewed Codex session id",
    re.I,
)
OTHER_TOPIC = re.compile(
    r"(?<![a-zA-Z])KDB(?![a-zA-Z])|zookeeper|ZooKeeper|ccswitch|多数据库统一管理平台",
    re.I,
)


def is_agent_related(c: str) -> bool:
    return bool(AGENT_STRONG.search(c) or AGENT_WEAK.search(c))


def is_kit_related(c: str) -> bool:
    return bool(KIT_RELATED.search(c))


def keep_entry(o: dict) -> bool:
    c = o.get("content", "") or ""
    if not c.strip():
        return False
    if NOISE.search(c):
        return False

    agent = is_agent_related(c)
    kit = is_kit_related(c)
    other_cwd = bool(OTHER_CWD.search(c))
    other_topic = bool(OTHER_TOPIC.search(c))

    # omnidev-agent 或 omnidev-kit（OD skill）相关内容 — 保留
    if agent or kit:
        # 纯 KDB 业务讨论（无 agent/kit 语境）仍剔除
        if other_topic and not agent and not kit:
            return False
        # 在其它仓库 cwd 下做 /od、装 skill 等 — 仍属 kit 流程，保留
        if other_cwd and not agent and not kit:
            return False
        return True

    # Cursor 协作摘要（无 rollout 来源）— 默认保留，除非明确其它项目
    if o.get("source") == "cursor" and not o.get("session_file"):
        if other_cwd or other_topic:
            return False
        return True

    if other_cwd or other_topic:
        return False

    return False


def parse_ts(ts: str) -> float:
    try:
        return datetime.fromisoformat(ts.replace("Z", "+00:00")).timestamp()
    except ValueError:
        return 0.0


def render_md(entries: list[dict], day: str) -> str:
    lines = [
        f"# {day[:4]}-{day[4:6]}-{day[6:8]} — AI collaboration log (omnidev-agent + OD skill)",
        "",
    ]
    turn = 0
    i = 0
    cur_session = ""
    while i < len(entries):
        e = entries[i]
        sf = e.get("session_file", "")
        if sf and sf != cur_session:
            if len(lines) > 2:
                lines += ["---", ""]
            cur_session = sf
            lines += [f'### Session `{e.get("session_id", "")}`', f"*`{sf}`*", ""]
        if e["role"] == "user":
            turn += 1
            title = e["content"].splitlines()[0][:80]
            src = f" ({e.get('source', '')})" if e.get("source") else ""
            lines += [f"## Turn {turn} — {title}", "", f"**用户**{src}: {e['content']}", ""]
            i += 1
            while i < len(entries) and entries[i]["role"] == "assistant":
                a = entries[i]
                src = f" ({a.get('source', '')})" if a.get("source") else ""
                lines.append(f"**助手**{src}: {a['content']}")
                if a.get("tool_calls"):
                    lines += ["", "**工具**: " + ", ".join(f"`{t}`" for t in a["tool_calls"][:25]), ""]
                else:
                    lines.append("")
                i += 1
        elif e["role"] == "assistant":
            turn += 1
            src = f" ({e.get('source', '')})" if e.get("source") else ""
            lines += [f"## Turn {turn} — (assistant)", "", f"**助手**{src}: {e['content']}", ""]
            i += 1
        else:
            i += 1
    return "\n".join(lines).rstrip() + "\n"


def main() -> int:
    logs = Path(sys.argv[1] if len(sys.argv) > 1 else ".ai_history/logs")
    for fp in sorted(logs.glob("*-session.jsonl")):
        day = fp.name[:8]
        raw = [json.loads(line) for line in fp.open(encoding="utf-8") if line.strip()]
        kept = [o for o in raw if keep_entry(o)]
        kept.sort(key=lambda o: (parse_ts(o.get("timestamp", "")), o["role"] == "assistant"))
        removed = len(raw) - len(kept)
        print(f"{fp.name}: {len(raw)} -> {len(kept)} (removed {removed})")
        md = logs / f"{day}-session.md"
        if kept:
            with fp.open("w", encoding="utf-8") as f:
                for o in kept:
                    f.write(json.dumps(o, ensure_ascii=False) + "\n")
            md.write_text(render_md(kept, day), encoding="utf-8")
        else:
            fp.unlink(missing_ok=True)
            md.unlink(missing_ok=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
