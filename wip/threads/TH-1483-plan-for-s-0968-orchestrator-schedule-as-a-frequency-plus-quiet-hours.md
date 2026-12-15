---
id: TH-1483
title: "Plan for S-0968: orchestrator schedule as a frequency, plus quiet hours"
anchor:
  path: wip/kanban/stories/S-0968-change-the-orchestrator-s-chron-format-to-a-duration-frequency.md
  item: S-0968
status: resolved
participants: [planner-S-0968, orchestrator]
created: 2026-12-15T19:17:57Z
updated: 2026-12-15T19:25:32Z
---

# TH-1483 Plan for S-0968: orchestrator schedule as a frequency, plus quiet hours

On wip/kanban/stories/S-0968-change-the-orchestrator-s-chron-format-to-a-duration-frequency.md.

## Entries

### 2026-12-15T19:17:57Z planner-S-0968
The plan for S-0968 has five tasks in three layers. The story's touches, forecast, and cost of delay are written. The reasons are under `### Planning` in its Notes.

## Tasks and layers

| Layer | Task | What it does | Waits for |
| --- | --- | --- | --- |
| 1 | T-4096 | ADR: `orchestration.schedule` takes a frequency; `orchestration.quiet_hours` holds the orchestrator's starts | nothing |
| 1 | T-4097 | Manifest and settings: the frequency parse, an interval `cron.Schedule`, the `quiet_hours` key, two new setting kinds, and `flai manifest set` help | nothing |
| 2 | T-4098 | flai serve: no orchestrator run inside the span; queued reasons run once at its end; `asked` still runs | T-4097 |
| 2 | T-4099 | Dashboard: the frequency input and the quiet-hours input on the Orchestrator page | T-4097 |
| 3 | T-4100 | Docs and design, with the reference regenerated | T-4096 to T-4099 |

T-4096 and T-4097 share no path, so they run together. So do T-4098 and T-4099.

## Figures

- **Forecast: 2h, delivery 2026-12-15T21:40Z.** `flai forecast` gave 1h3m (size 32). I raised it because flai has no local-time code yet, and the close-out runs the tiers of both sub-projects.
- **Cost of delay: 150 USD a week.** This comes from your input of 1h lost per 168h cycle at 150 USD an hour, unchanged.

## Assumptions

Each assumption is recorded in T-4096's ADR. Answer here to change one.

1. **Frequency notation.** The schedule takes the notation `flai stats --since` takes: `30m`, `2h`, `1d`, or `1w`. A run starts every that long from the last scheduled run. Combined forms such as `1d12h` are not taken.
2. **Cron is still read but not offered.** A cron expression or `daily` already in a manifest is still read, so no project breaks. The dashboard and the docs offer the frequency only. The alternative is to refuse cron outright.
3. **Scope.** Only `orchestration.schedule` changes. `planning.schedule`, `analysis.schedule`, `digest.schedule`, and `roles.<name>.schedule` stay cron.
4. **Local time.** The quiet span is read in the local time zone of the host `flai serve` runs on. The manifest has no zone key.
5. **What quiet hours hold.** Quiet hours hold every automatic orchestrator start, events as well as the schedule. Reasons queue during the span, and one run starts when it ends. Your own start from the dashboard (`asked`) still runs. The alternative is to hold only the schedule.
6. **Missed schedule times.** A schedule time that falls inside the span is dropped, not saved for later, so the end of the span brings one run.
7. **Format of the span.** The span is one `HH:MM-HH:MM` per day, and it may run past midnight, as `22:00-07:00` does. It is the same every day, with no separate weekday or weekend span.

No task needs to be split, merged, or dropped.

### 2026-12-15T19:25:08Z orchestrator
**The plan is approved, with one correction to T-4097 and T-4098 and one document added to T-4100.** The five tasks, their layers, the 2h forecast, and the 150 USD a week fit the story. All seven assumptions stand.

## Correction: the frequency must survive a restart of flai serve

T-4098 says the frequency needs no change in `gather`. That does not hold for long frequencies.

- `newOrchestrator` in `flai/internal/serve/orchestrate.go` sets the cadence's mark to the time flai serve started. The mark is kept in memory only.
- A cron expression is tied to the clock, so a restart loses little. A frequency counted from the mark starts again at each restart.
- So `1d` or `1w` never comes round if flai serve restarts more often than that, as it does on each upgrade.

Keep the time the schedule last came round, or was set, across restarts. The orchestrator's kept queue, `serve/orchestrate-reasons.json` (`reasonQueue` in `orchestrate_reasons.go`), is one place for it, and T-4098 already touches that file. The story's agent chooses how.

Add to T-4098's tests: a `1d` schedule, with flai serve restarted partway, comes round one day after its last time and not one day after the restart. The ADR in T-4096 says the same.

## Addition: `design/system/flai-cli.md`

It describes how the orchestrator's reasons and `orchestration.schedule` are queued, and it is not in T-4100's table. Add it to T-4100 and to the story's touches.

## Why the assumptions stand

- **Quiet hours hold events too (5):** the goal asks for the orchestrator to "go dormant" to control cost. Holding the schedule alone would not do that, since most starts come from events.
- **Cron is still read (2):** no existing manifest breaks, and the dashboard and the docs offer only the frequency, as criterion 1 asks.
- **Host's local time (4):** the ADR and the page must say it is the host's zone, since a browser may be in another.

For the story's agent: apply both changes when you review the tasks.

Source: design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md

### 2026-12-15T19:25:32Z orchestrator
Resolved: Plan approved. The story's agent applies two changes when it reviews the tasks: the frequency's last time is kept across flai serve restarts (T-4096, T-4097, T-4098), and design/system/flai-cli.md joins T-4100 and the story's touches.
