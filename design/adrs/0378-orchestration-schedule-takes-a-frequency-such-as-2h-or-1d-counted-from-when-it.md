---
id: ADR-0378
title: "orchestration.schedule takes a frequency such as 2h or 1d, counted from when it last came round across restarts of flai serve, and orchestration.quiet_hours names a span of the host's day in which flai serve starts the orchestrator only when the operator asks"
status: accepted
date: 2026-12-15
supersedes: []
superseded_by: []
refines: [ADR-0209]
topics: [orchestration, cli]
---

# ADR-0378 orchestration.schedule takes a frequency such as 2h or 1d, counted from when it last came round across restarts of flai serve, and orchestration.quiet_hours names a span of the host's day in which flai serve starts the orchestrator only when the operator asks

## Context

[ADR-0209](0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md) §1 gives the orchestrator a periodic look, `orchestration.schedule`, unset by default. It is a five-field cron expression in UTC, or `daily`.

The operator asked in S-0968 for two changes:

- A cron expression is opaque to most people. The schedule should take the duration notation flai takes elsewhere: `m`, `h`, `d`, and `w`.
- The operator wants to control cost with a quiet period: a span of the day, in their local time, in which the orchestrator is dormant.

Most of the orchestrator's starts come from events, not from the schedule. Holding the schedule alone would leave most of the cost.

`flai serve` kept the time the schedule last came round in memory, and took its own start for it after a restart. A cron expression is tied to the clock, so a restart cost it little. A frequency is counted from that time, so `1d` would never come round on a host whose `flai serve` restarts more often than daily, as it does on each upgrade.

## Decision

`orchestration.schedule` takes a frequency such as `2h` or `1d`, counted from when it last came round across restarts of `flai serve`, and `orchestration.quiet_hours` names a span of the host's day in which `flai serve` starts the orchestrator only when the operator asks.

1. **The frequency.** It is one duration of a minute or more: days (`1d`), weeks (`1w`), or a Go duration (`30m`, `2h`, `1h30m`), as `flai stats --since` takes one. Days and weeks are 24 and 168 hours, and do not combine with other units. The schedule comes round that long after it last came round, or after it was set.
2. **It survives a restart.** `flai serve` keeps the frequency and the time it last came round, or was set, with the orchestrator's queued reasons in `serve/orchestrate-reasons.json`. A frequency that fell due while `flai serve` was down comes round once when it starts. Turning the `orchestrate` host action off forgets the time.
3. **A cron expression or `daily` is still read**, in UTC and as before, so no manifest breaks. The dashboard and the documentation offer the frequency alone.
4. **The other schedules stay cron.** `planning.schedule`, `analysis.schedule`, `digest.schedule`, and `roles.<name>.schedule` are unchanged.
5. **Quiet hours.** `orchestration.quiet_hours` is one span, `HH:MM-HH:MM` in 24-hour time, the same every day, in the local time zone of the host `flai serve` runs on. The start is inside the span and the end is not. A span whose end is before its start runs past midnight, as `22:00-07:00` does. One whose end is its start is refused. Unset means no quiet hours.
6. **What they hold.** Inside the span `flai serve` starts no orchestrator run for an event or the schedule. Reasons stay queued, and one run starts for all of them when the span ends. A run going when the span starts goes on to its end.
7. **The operator's word passes.** Turning `orchestrate` on, or starting the orchestrator from its page or with `flai serve orchestrate start`, starts a run inside the span. That run takes every reason queued.
8. **A schedule time inside the span is dropped**, not deferred. It counts as having come round, so the next is one frequency later. There is one exception. When no time the schedule has in the next eight days falls outside the span, as with `1d` set at 23:00 under `22:00-07:00`, dropping it would silence the schedule for good. Such a time comes round when the span ends.

This refines ADR-0209 §1 and §2. The rest of it stands.

## Consequences

- The operator sets both on the Orchestrator page, or with `flai manifest set`, with no cron expression to write.
- Overnight the orchestrator costs nothing unless the operator starts it. A thread or a story in review that comes at night waits for the morning.
- The span holds the orchestrator alone. Stories' agents, the planner, the analyzer, the curator, and the merge queue run as before.
- The span follows the host's zone and its daylight saving. An operator in another zone than the host writes the host's times.
- A story's agent whose thread only the orchestrator would answer waits out the span.
- An older flai reports a frequency as a schedule that does not parse, and ignores `orchestration.quiet_hours`.

## Alternatives considered

- **Cron as the only form, with help text.** It stays opaque, which is what the operator asked to change.
- **Refuse cron outright.** It breaks manifests that have one, for no gain.
- **Translate the frequency into a cron expression.** Cron cannot say every 90 minutes or every 5 days evenly, and a translated time would be tied to the clock in UTC.
- **Quiet hours that hold the schedule alone.** Most starts come from events, so most of the cost would stay.
- **A time zone key in the manifest.** It is one more setting to get wrong. The host is the operator's machine, and its zone is the operator's.
- **Defer every schedule time to the span's end.** It adds a run every morning that a frequency of a few hours does not need. It is kept for the schedule that would otherwise never come round.
