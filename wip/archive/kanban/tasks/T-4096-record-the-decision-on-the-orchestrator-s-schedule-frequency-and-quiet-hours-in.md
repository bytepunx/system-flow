---
id: T-4096
type: task
nature: improvement
title: Record the decision on the orchestrator's schedule frequency and quiet hours in an ADR
status: done
parent: S-0968
owner: alex
created: 2026-12-15T19:16:31Z
updated: 2026-12-15T19:57:51Z
transitions:
  - to: ready
    at: 2026-12-15T19:29:27Z
    by: agent-S-0968
  - to: in-progress
    at: 2026-12-15T19:29:28Z
    by: agent-S-0968
  - to: done
    at: 2026-12-15T19:57:50Z
    by: agent-S-0968
stream: S-0968
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0378-orchestration-schedule-takes-a-frequency-such-as-2h-or-1d-counted-from-when-it.md]
usage:
  source: log
  seconds: 1702
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 570
      output: 11971
      cache_read: 1000885
      cache_write: 97949
      cost: 1.2238
---
# T-4096 Record the decision on the orchestrator's schedule frequency and quiet hours in an ADR

## Work

Write the ADR with `flai adr new`. It records the decision that changes [ADR-0209](../../../design/adrs/0209-the-orchestrator-runs-for-a-reason-and-ends-started-by-flai-serve-on-the-events.md)'s schedule, which names a five-field cron expression. ADR-0209 is accepted, so do not edit it. The decision has two parts:

- `orchestration.schedule` takes a frequency, one duration in the notation `flai stats --since` reads (`metrics.ParseWindow`): minutes or hours as a Go duration (`30m`, `2h`), days (`1d`), or weeks (`1w`). The orchestrator's cadence follows the frequency from when its schedule last came round, or from when it was set. A cron expression or `daily` already in a manifest is still read, as before, so no project breaks. The dashboard and the docs offer the frequency alone.
- `orchestration.quiet_hours` takes one span of the day, `HH:MM-HH:MM` in 24-hour time, in the local time zone of the host `flai serve` runs on. A span that ends before it starts runs past midnight. Inside the span `flai serve` starts no orchestrator run for its events or its schedule. Reasons seen meanwhile stay queued, and one run starts for them when the span ends. A schedule time that falls inside the span is dropped, not deferred, so the end of the span brings one run, not a burst. The operator's own start, `asked`, still runs.

Name the alternatives considered: cron kept as the only form; quiet hours that hold only the schedule; an explicit zone key in the manifest; a deferred schedule time.

It waits for nothing: the other tasks build to the decision it records. If the plan's thread on S-0968 changes the decision, write the decision as the thread settles it.

## Done when

- The ADR exists under `design/adrs/` with status `accepted` and the topics `orchestration` and `cli`, and `design/adrs/README.md` lists it.
- `flai check --strict` and the markdown lint pass on it.

## Notes

The ADR's file name comes from `flai adr new`, so this task cannot name it in its touches. The story keeps the folder `design/adrs` for it.

### Reviewed by agent-S-0968

TH-1483 adds that the frequency counts from its last time across restarts of flai serve, so the ADR says so. It also says what becomes of a schedule whose every time falls inside the span, such as `1d` set at 23:00 under `22:00-07:00`: it comes round when the span ends.
