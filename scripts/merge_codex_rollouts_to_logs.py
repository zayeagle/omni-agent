#!/usr/bin/env python3
"""Merge Codex omnidev-kit rollout JSONL sessions into .ai_history/logs/."""

from __future__ import annotations

import hashlib
import json
import os
import re
import sys
from dataclasses import dataclass, field
from datetime import datetime, timezone
from pathlib import Path
from zoneinfo import ZoneInfo

TZ = ZoneInfo("Asia/Shanghai")
ROLLOUT_RE = re.compile(
    r"rollout-(?P<dt>\d{4}-\d{2}-\d{2}T\d{2}-\d{2}-\d{2})-(?P<id>[^.]+)\.jsonl$"
)


@dataclass
class Entry:
    timestamp: str
    role: str
    content: str
    tool_calls: list[str] = field(default_factory=list)
    source: str = ""
    session_id: str = ""
    session_file: str = ""
    sort_key: float = 0.0

    def fingerprint(self) -> str:
        norm = re.sub(r"\s+", " ", self.content.strip())[:1200]
        return hashlib.sha256(f"{self.role}\0{norm}".encode()).hexdigest()

    def to_json(self) -> dict:
        out = {
            "timestamp": self.timestamp,
            "role": self.role,
            "content": self.content,
        }
        if self.tool_calls:
            out["tool_calls"] = self.tool_calls
        if self.source:
            out["source"] = self.source
        if self.session_id:
            out["session_id"] = self.session_id
        if self.session_file:
            out["session_file"] = self.session_file
        return out


def parse_rollout_filename(name: str) -> tuple[float, str, str]:
    m = ROLLOUT_RE.match(name)
    if not m:
        return (0.0, "", name)
    dt = datetime.strptime(m.group("dt"), "%Y-%m-%dT%H-%M-%S").replace(tzinfo=TZ)
    return (dt.timestamp(), m.group("id"), name)


def fmt_ts(dt: datetime) -> str:
    return dt.astimezone(TZ).strftime("%Y-%m-%dT%H:%M:%S%z").replace("+0800", "+08:00")


def parse_ts(ts: str) -> float:
    for fmt in (
        "%Y-%m-%dT%H:%M:%S%z",
        "%Y-%m-%dT%H:%M:%SZ",
        "%Y-%m-%dT%H:%M:%S.%fZ",
    ):
        try:
            if ts.endswith("Z"):
                return datetime.strptime(ts, fmt).replace(tzinfo=timezone.utc).timestamp()
            return datetime.strptime(ts, fmt).timestamp()
        except ValueError:
            continue
    try:
        return datetime.fromisoformat(ts.replace("Z", "+00:00")).timestamp()
    except ValueError:
        return 0.0


def summarize_tool(payload: dict) -> str:
    kind = payload.get("type", "")
    name = payload.get("name") or payload.get("tool_name") or kind
    args_raw = payload.get("arguments") or payload.get("input") or ""
    brief = ""
    if isinstance(args_raw, str) and args_raw:
        try:
            args = json.loads(args_raw)
        except json.JSONDecodeError:
            args = {}
        if isinstance(args, dict):
            if name in ("exec_command", "shell"):
                brief = str(args.get("cmd") or args.get("command") or "")[:120]
            elif name in ("read_file", "write_file", "apply_patch"):
                brief = str(args.get("path") or args.get("file") or "")[:120]
            elif name == "view_image":
                brief = str(args.get("path") or "")[:120]
            else:
                brief = json.dumps(args, ensure_ascii=False)[:120]
    if brief:
        return f"{name}: {brief}"
    return str(name)


def extract_rollout(path: Path, session_file: str) -> list[Entry]:
    entries: list[Entry] = []
    session_id = ""
    pending_tools: list[str] = []
    user_ts = ""
    user_content = ""
    agent_parts: list[str] = []
    agent_ts = ""

    def flush_turn() -> None:
        nonlocal user_ts, user_content, agent_parts, agent_ts, pending_tools
        if not user_content.strip():
            pending_tools = []
            agent_parts = []
            return
        if agent_parts:
            content = "\n\n".join(p for p in agent_parts if p and p.strip())
            if content.strip():
                e = Entry(
                    timestamp=agent_ts or user_ts,
                    role="assistant",
                    content=content,
                    tool_calls=list(pending_tools),
                    source="codex-rollout",
                    session_id=session_id,
                    session_file=session_file,
                )
                e.sort_key = parse_ts(e.timestamp)
                entries.append(e)
        pending_tools = []
        agent_parts = []
        agent_ts = ""

    with path.open(encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            obj = json.loads(line)
            typ = obj.get("type")
            ts = obj.get("timestamp", "")
            payload = obj.get("payload") or {}

            if typ == "session_meta" and isinstance(payload, dict):
                session_id = str(payload.get("session_id") or payload.get("id") or "")
                continue

            if typ == "response_item" and isinstance(payload, dict):
                ptype = payload.get("type")
                if ptype in ("function_call", "custom_tool_call", "tool_search_call"):
                    pending_tools.append(summarize_tool(payload))
                continue

            if typ != "event_msg" or not isinstance(payload, dict):
                continue

            et = payload.get("type")
            if et == "user_message":
                flush_turn()
                msg = (payload.get("message") or "").strip()
                if not msg:
                    continue
                user_content = msg
                user_ts = fmt_ts(
                    datetime.fromisoformat(ts.replace("Z", "+00:00")).astimezone(TZ)
                )
                e = Entry(
                    timestamp=user_ts,
                    role="user",
                    content=user_content,
                    source="codex-rollout",
                    session_id=session_id,
                    session_file=session_file,
                )
                e.sort_key = parse_ts(e.timestamp)
                entries.append(e)
            elif et == "agent_message":
                msg = (payload.get("message") or "").strip()
                if not msg:
                    continue
                if not agent_ts:
                    agent_ts = fmt_ts(
                        datetime.fromisoformat(ts.replace("Z", "+00:00")).astimezone(TZ)
                    )
                agent_parts.append(msg)

    flush_turn()
    return entries


def load_existing(path: Path) -> list[Entry]:
    if not path.exists():
        return []
    out: list[Entry] = []
    with path.open(encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            obj = json.loads(line)
            e = Entry(
                timestamp=obj.get("timestamp", ""),
                role=obj.get("role", ""),
                content=obj.get("content", ""),
                tool_calls=list(obj.get("tool_calls") or []),
                source=obj.get("source", "cursor"),
                session_id=obj.get("session_id", ""),
                session_file=obj.get("session_file", ""),
            )
            e.sort_key = parse_ts(e.timestamp)
            out.append(e)
    return out


def normalize_timestamp(ts: str) -> str:
    if not ts:
        return ts
    return fmt_ts(datetime.fromtimestamp(parse_ts(ts), TZ))


def merge_entries(existing: list[Entry], new: list[Entry]) -> list[Entry]:
    merged = existing + new
    merged.sort(key=lambda e: (e.sort_key, e.role == "assistant", e.fingerprint()))

    seen: dict[str, Entry] = {}
    result: list[Entry] = []
    for e in merged:
        fp = e.fingerprint()
        prev = seen.get(fp)
        if prev is None:
            seen[fp] = e
            result.append(e)
            continue
        # Prefer richer record on duplicate content.
        prev_score = len(prev.content) + len(prev.tool_calls) * 50
        cur_score = len(e.content) + len(e.tool_calls) * 50
        if cur_score > prev_score:
            idx = result.index(prev)
            result[idx] = e
            seen[fp] = e
    result.sort(key=lambda e: (e.sort_key, e.role == "assistant"))
    for e in result:
        e.timestamp = normalize_timestamp(e.timestamp)
        e.sort_key = parse_ts(e.timestamp)
    result.sort(key=lambda e: (e.sort_key, e.role == "assistant"))
    return result


def day_key(ts: str) -> str:
    dt = datetime.fromtimestamp(parse_ts(ts), TZ)
    return dt.strftime("%Y%m%d")


def render_md(entries: list[Entry]) -> str:
    lines: list[str] = []
    current_session = ""
    turn = 0

    i = 0
    while i < len(entries):
        e = entries[i]
        if e.session_file and e.session_file != current_session:
            if lines:
                lines.append("---")
                lines.append("")
            current_session = e.session_file
            lines.append(f"### Codex session `{e.session_id}`")
            lines.append(f"*File: `{e.session_file}`*")
            lines.append("")

        if e.role == "user":
            turn += 1
            title = e.content.splitlines()[0][:80]
            lines.append(f"## Turn {turn} — {title}")
            lines.append("")
            src = f" ({e.source})" if e.source else ""
            lines.append(f"**用户**{src}: {e.content}")
            lines.append("")
            i += 1
            while i < len(entries) and entries[i].role == "assistant":
                a = entries[i]
                src = f" ({a.source})" if a.source else ""
                lines.append(f"**助手**{src}: {a.content}")
                if a.tool_calls:
                    lines.append("")
                    lines.append("**工具**: " + ", ".join(f"`{t}`" for t in a.tool_calls[:30]))
                    if len(a.tool_calls) > 30:
                        lines.append(f"… +{len(a.tool_calls) - 30} more")
                lines.append("")
                i += 1
            continue

        if e.role == "assistant":
            turn += 1
            lines.append(f"## Turn {turn} — (assistant)")
            lines.append("")
            src = f" ({e.source})" if e.source else ""
            lines.append(f"**助手**{src}: {e.content}")
            if e.tool_calls:
                lines.append("")
                lines.append("**工具**: " + ", ".join(f"`{t}`" for t in e.tool_calls[:30]))
            lines.append("")
        i += 1

    return "\n".join(lines).rstrip() + "\n"


def main() -> int:
    if len(sys.argv) < 3:
        print("usage: merge_codex_rollouts_to_logs.py <rollout_dir> <logs_dir>", file=sys.stderr)
        return 2

    rollout_dir = Path(sys.argv[1])
    logs_dir = Path(sys.argv[2])
    logs_dir.mkdir(parents=True, exist_ok=True)

    files = sorted(
        (p for p in rollout_dir.glob("rollout-*.jsonl") if p.is_file()),
        key=lambda p: parse_rollout_filename(p.name),
    )
    if not files:
        print(f"no rollout files in {rollout_dir}", file=sys.stderr)
        return 1

    by_day: dict[str, list[Entry]] = {}
    total_new = 0
    for p in files:
        new_entries = extract_rollout(p, p.name)
        total_new += len(new_entries)
        for e in new_entries:
            by_day.setdefault(day_key(e.timestamp), []).append(e)

    all_days = set(by_day)
    for p in logs_dir.glob("*-session.jsonl"):
        all_days.add(p.name[:8])

    stats = []
    for day in sorted(all_days):
        jsonl_path = logs_dir / f"{day}-session.jsonl"
        existing = load_existing(jsonl_path)
        merged = merge_entries(existing, by_day.get(day, []))
        if not merged:
            continue
        with jsonl_path.open("w", encoding="utf-8") as f:
            for e in merged:
                f.write(json.dumps(e.to_json(), ensure_ascii=False) + "\n")
        md_path = logs_dir / f"{day}-session.md"
        header = f"# {day[:4]}-{day[4:6]}-{day[6:8]} — AI collaboration log\n\n"
        md_path.write_text(header + render_md(merged), encoding="utf-8")
        stats.append((day, len(merged), len(by_day.get(day, []))))

    print(f"Processed {len(files)} rollout files, extracted {total_new} entries.")
    for day, total, codex in sorted(stats):
        print(f"  {day}: {total} entries ({codex} from codex-rollout)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
