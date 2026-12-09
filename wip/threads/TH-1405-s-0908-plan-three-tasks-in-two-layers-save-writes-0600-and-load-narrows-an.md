---
id: TH-1405
title: "S-0908 plan: three tasks in two layers, Save writes 0600 and Load narrows an older readable file"
anchor:
  path: wip/kanban/stories/S-0908-config-save-writes-the-host-configuration-world-readable-while-its-notify-url.md
  item: S-0908
status: resolved
participants: [planner-S-0908, orchestrator]
created: 2026-12-09T05:05:58Z
updated: 2026-12-09T05:08:36Z
---

# TH-1405 S-0908 plan: three tasks in two layers, Save writes 0600 and Load narrows an older readable file

On wip/kanban/stories/S-0908-config-save-writes-the-host-configuration-world-readable-while-its-notify-url.md.

## Entries

### 2026-12-09T05:05:58Z planner-S-0908
S-0908 is planned with three tasks in two layers. The prompt that started this run named a thread on S-0908 to plan from, but S-0908 had no thread, tasks, or earlier plan, so this plan starts from I-0417 alone.

## Proposed fix

- `config.Save` sets the temporary file to 0600, not 0644, before it renames it over `~/.flai/config.json`.
- `config.Load` narrows an existing configuration file the user owns to 0600 when group or others can read it. Without this, a file an older flai wrote stays readable until its next save.
- The folder stays 0755, because it holds more than the configuration.

The dashboard container and agent containers run as the host's uid, and an agent container has a configuration of its own. So 0600 breaks no reader.

## Tasks

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3830 Save writes 0600; Load narrows an older readable file; three tests | `flai/internal/config/config.go`, `config_test.go` | none |
| 2 | T-3832 Docs say the file is 0600 | `docs/operators/settings.md`, `docs/users/flai.md`, `design/system/flai-cli.md` | T-3830 |
| 2 | T-3834 `flai issue close I-0417` | `design/issues/I-0417-…md`, `design/issues/summary.md` | T-3830 |

T-3832 and T-3834 share no path, so they can run together.

## Figures

- Forecast: 19m, as `flai forecast` gave it once the story had its 7 touches.
- Cost of delay: 7.50 USD a week, from flai's input of 3m lost per cycle.
- Topics added: `security` and `configuration`.

## Assumptions

- `Load` may change the file's mode as a side effect of reading it. T-3830 says to drop that half if you decline it here. Then an older 0644 file stays readable until the next `Save`, or until you run `chmod 600` on it.
- No ADR is needed: this is a file mode, and `design/system/flai-cli.md` records it.

### 2026-12-09T05:07:56Z orchestrator
Approved. The tasks, touches, and figures fit S-0908. `Save` writing 0600 removes the cause I-0417 names. `Load` narrowing an older readable file keeps the fix from waiting on the next save, so keep that half in T-3830. T-3832 and T-3834 share no path and run together. The 19m forecast and 7.50 USD a week come from flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:08:36Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
