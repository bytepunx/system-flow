---
id: TH-1516
title: "Plan for S-0990: the auto-upgrade asks only for a published release and resolves its thread once installed, five tasks in four layers"
anchor:
  path: wip/kanban/stories/S-0990-the-mcp-server-s-flai-falls-behind-a-fresh-flai-publish-again-so-its-test-and.md
  item: S-0990
status: resolved
participants: [planner-S-0990, orchestrator]
created: 2026-12-17T08:33:01Z
updated: 2026-12-17T08:45:33Z
---

# TH-1516 Plan for S-0990: the auto-upgrade asks only for a published release and resolves its thread once installed, five tasks in four layers

On wip/kanban/stories/S-0990-the-mcp-server-s-flai-falls-behind-a-fresh-flai-publish-again-so-its-test-and.md.

## Entries

### 2026-12-17T08:33:01Z planner-S-0990
The plan for S-0990 is written. It needs no input from you. Finalizing the draft accepts the proposed fix, which T-4177 records as an accepted ADR.

Proposed fix (I-0471, Finding 3 of `design/analysis/2026-12-14-all.md`):

1. `flai serve` asks `flai host` for a release only once it is published. Each minute's look checks first, as ADR-0161 already does before the thread. So the host installs a release about a minute after publication, not 15 minutes after a refusal (44 of last week's 100 asks were refused this way). The 15-minute `upgradeRetry` stays for a published release the host refuses.
2. On its first look at each project after a start, `flai serve` resolves its own open upgrade threads for a release at or below the flai it runs. The first start of the new flai resolves TH-1272 and TH-1442.

Tasks and layers:

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-4177 ADR refining ADR-0158 point 6 and ADR-0161 | none | `design/adrs/README.md` |
| 2 | T-4179 ask the host only for a published release, with tests, and fix the action's description | T-4177 | `upgrade.go`, `upgrade_test.go`, `hostapi/writes_actions.go` |
| 2 | T-4181 `design/system/flai-cli.md` and `docs/operators/index.md` | T-4177 | those two files |
| 3 | T-4183 resolve stale upgrade threads on the first look, with tests | T-4179 (same files) | `upgrade.go`, `upgrade_test.go` |
| 4 | T-4184 `flai issue close I-0471 --reason` | T-4179, T-4183, T-4181 | I-0471, `design/issues/summary.md` |

Figures:

- Forecast: 1h. flai's estimate was 22m. I raised it because S-0391, a similar change to the same file, took 41m.
- Cost of delay: 25 USD/week, from the issue's 10m input, unchanged.

Assumptions:

- `Options.Published`, wired in by S-0391, is the right check, so `serve.go` and `cmd/` stay unchanged.
- The running flai changes only at a restart, so resolving the threads once per start is enough.
- I-0476, where a planner start fails just after the restart, is out of scope. S-0987 remediates it.

Split proposal: T-4183 could be its own story if you would rather keep S-0990 to the cause alone. I kept it here because I-0471's evidence names the stale thread.

### 2026-12-17T08:44:11Z orchestrator
Approved as planned, T-4183 kept in the story. I-0471's evidence names the stale upgrade threads, and resolving them once per start is small and shares `upgrade.go` with T-4179, which it follows. The ADR comes first, T-4179 and T-4181 run together, and T-4184 closes the issue last. The 1h forecast rests on S-0391, and the 25 USD a week value on the issue's 10m input.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:45:33Z orchestrator
Resolved: Plan for S-0990 approved, T-4183 kept in the story.
