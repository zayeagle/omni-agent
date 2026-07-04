# omnidev-agent

[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**omnidev-agent** is a terminal AI coding agent (Go + [tview](https://github.com/rivo/tview) TUI by default; legacy [Bubbletea](https://github.com/charmbracelet/bubbletea) alt-screen optional). It runs an agent pipeline — intent → assess → plan → parallel sub-agents → tool loop — in interactive TUI or headless mode (`-p`), with permission-gated writes/edits/shell/delete, checkpoint resume, and session snapshots. Supports OpenAI, DeepSeek, Anthropic, OpenAI-compatible gateways, plus Skills and MCP extensions.

---

## Developed with OmniDev (`/od`)

This agent was built **end-to-end** using the [**OmniDev workflow skill**](https://github.com/zayeagle/omnidev-kit) — trigger with the `/od` prefix in Cursor, Claude Code, or Codex. The skill enforces a Phase 0→5 lifecycle: **Assessment → Blueprint → Design & Plan → Development → Testing → Deploy**, with state persisted under `docs/omnidev-state/`.

| Resource | Description |
|----------|-------------|
| [**omnidev-kit**](https://github.com/zayeagle/omnidev-kit) | OmniDev skill (`skills/od/SKILL.md`), engine rules, install/update (`/od up`) |
| [`docs/omnidev-state/`](docs/omnidev-state/README.md) | Phase 0–5 state: blueprint, plan, design, progress, test plan/report, release notes |
| [`.ai_history/logs/`](.ai_history/logs/README.md) | Curated AI collaboration logs (2026-06-26 → 2026-07-04, `/od` lifecycle) |
| [`OD-LIFECYCLE.jsonl`](.ai_history/logs/OD-LIFECYCLE.jsonl) | Phase checkpoint index (14 entries) |

**0→1 snapshot**: 47 tasks (T1–T47), P2 MVP through P7 platform runtime; all complete per [`03-progress.md`](docs/omnidev-state/main/03-progress.md). Latest commit baseline: `9ecdc08`.

---

## Features

| Feature | Description |
|---------|-------------|
| **TUI** | [tview](https://github.com/rivo/tview) driver (default) with legacy Bubbletea alt-screen; **Ctrl+T** hot-swap; task checklist, pipeline steps, scrollable transcript |
| **Headless mode** | `omnidev-agent -p "task"` for one-shot runs (CI / scripts) |
| **Agent pipeline** | Intent → project assess → task plan → parallel sub-agents → tool loop |
| **Multi-LLM** | OpenAI, DeepSeek, Anthropic, and OpenAI-compatible gateways |
| **Checkpoint** | Resume or start fresh after interrupted multi-task runs |
| **Session persistence** | Runtime snapshots under `.ai_history/sessions/` |

---

## Quick Start

**Install and run from any directory:**

| Environment | Command |
|-------------|---------|
| Linux / macOS / WSL / Git Bash | `make deploy` |
| Windows (PowerShell) | `.\scripts\install.ps1` |

Then edit global config (`~/.omnidev-agent/config.json` or `%USERPROFILE%\.omnidev-agent\config.json`) — set `api_key`, `provider`, and `model` — and run:

```bash
omnidev-agent
```

**Develop in this repo** (build/run without installing):

```bash
git clone https://github.com/zayeagle/omnidev-agent.git
cd omnidev-agent
make config-local          # optional project override in ./.omnidev-agent.json
make config                # or global ~/.omnidev-agent/config.json
# edit the config file you created — set api_key, provider, model
make run                   # build bin/omnidev-agent and start TUI
```

---

## Usage

### TUI mode (default)

```bash
omnidev-agent
```

Enter a natural-language task, e.g. `Implement a snake game in deliverables/snake-game/`.

Default TUI driver is **tview** (stable on WSL / Windows Terminal). Press **Ctrl+T** to switch to Bubbletea alt-screen (or back) without losing session state. Set `tui_backend` in config or `OMNIDEV_TUI_BACKEND` to pick a driver at startup.

Common commands: `/help`, `/status`, `/model`, `/sessions`, `/clear`, `/yolo`, `quit`.

### Headless mode

```bash
omnidev-agent -p "run tests and summarize failures"
omnidev-agent -p "fix the bug" --yolo
omnidev-agent -p "task" --provider deepseek --model deepseek-chat
```

### CLI flags

| Flag | Description |
|------|-------------|
| `-p`, `--prompt` | Headless: run one prompt and exit |
| `--provider` | Override config provider |
| `--model` | Override config model |
| `--yolo` | Skip permission prompts |
| `-v`, `--version` | Print version and build time |

---

## Configuration

Minimal example (global or project `.omnidev-agent.json`):

```json
{
  "provider": "openai",
  "base_url": "https://api.openai.com/v1",
  "api_key":  "sk-your-key-here",
  "model":    "gpt-4o"
}
```

**Config locations**

| Scope | Path |
|-------|------|
| Project | `./.omnidev-agent.json` (cwd) |
| Global | `~/.omnidev-agent/config.json` (Windows: `%USERPROFILE%\.omnidev-agent\config.json`) |

**Priority:** CLI flags → environment variables → project config → global config → defaults.

See [docs/configuration-guide.md](docs/configuration-guide.md) for the full reference (all fields, LLM providers, tools, permissions, skills, MCP, debugging).

---

## Documentation

| Document | Description |
|----------|-------------|
| [Documentation Index](docs/README.md) | All docs + `/od` lifecycle entry |
| [OmniDev State (`/od` Phase 0–5)](docs/omnidev-state/README.md) | Blueprint, plan, progress, test, release — how this agent was built |
| [OmniDev Kit](https://github.com/zayeagle/omnidev-kit) | Workflow skill & rules repository |
| [Configuration & Usage Guide](docs/configuration-guide.md) | Full config, providers, tools, permissions, skills, MCP |
| [Requirements Spec](docs/需求文档.md) | Product requirements (Chinese) |
| [AI Dev Conventions](docs/ai-dev-conventions.md) | Rules for external coding assistants |

---

## Project layout

```
cmd/omnidev-agent/     Entry, TUI launcher, headless, CLI
internal/agent/        Agent loop, classify, decompose, checkpoint, sub-agents
internal/llm/          OpenAI / Anthropic providers, gateway adapters
internal/tools/        Tool registry and implementations
internal/tui/          Dual-backend TUI (tview default, bubbletea legacy)
internal/config/       Layered config loading
internal/session/      Session store and export
docs/                  Requirements and guides
```

### AI assistant conventions (Cursor / Codex / Claude Code)

When developing this repo with an external coding agent, see [`docs/ai-dev-conventions.md`](docs/ai-dev-conventions.md). Platform entry points: [`.cursor/rules/`](.cursor/rules/), [`AGENTS.md`](AGENTS.md), [`CLAUDE.md`](CLAUDE.md), [`rules/`](rules/).

---

## License

MIT
