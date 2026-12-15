---
id: T-4098
type: task
nature: improvement
title: Hold the orchestrator's starts in flai serve during orchestration.quiet_hours
status: done
parent: S-0968
owner: alex
created: 2026-12-15T19:16:54Z
updated: 2026-12-15T19:57:56Z
transitions:
  - to: ready
    at: 2026-12-15T19:57:47Z
    by: agent-S-0968
  - to: in-progress
    at: 2026-12-15T19:57:47Z
    by: agent-S-0968
  - to: done
    at: 2026-12-15T19:57:56Z
    by: agent-S-0968
stream: S-0968
tags: [cli]
touches: [flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_quiet_test.go]
after: [T-4097]
usage:
  source: log
  seconds: 9
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 52
      output: 1101
      cache_read: 92031
      cache_write: 9006
      cost: 0.1125
---
# T-4098 Hold the orchestrator's starts in flai serve during orchestration.quiet_hours

## Work

In `flai/internal/serve/orchestrate.go`, `gather` queues `scheduleReason` when the cadence comes round. The reason queue's `due` (`orchestrate_reasons.go`) starts a run once the coalesce window has passed. Use the parsed `orchestration.quiet_hours` from T-4097 there, at the time `look` is given, in the host's local zone:

- While the time is inside the span, start no orchestrator run for events or the schedule. Keep the reasons queued, and set the serving loop's wake (`wakeIn`) for the span's end.
- A schedule time that comes round inside the span advances the cadence's mark and queues no reason, so the span's end brings one run, not a burst.
- At the span's end, start one run for the reasons queued meanwhile, as the coalesce window would.
- The operator's own start (`asked`) runs inside the span as it does outside.
- Log once per span, in flai serve's journal, that the orchestrator is held for quiet hours until the end time.

The frequency form of `orchestration.schedule` needs no change in `gather`: `cadence.due` calls `Next(mark)`, which T-4097's interval schedule answers. Check this with a test.

Waits for T-4097: it reads the span and the interval schedule that T-4097 adds to `manifest.Orchestration`.

## Done when

- `go test ./internal/serve/...` in `flai/` passes. The tests cover, with a fixed local zone and a clock the test sets:
  - a schedule of `2h` coming round every two hours;
  - an event inside the span starting no run, and one run at the span's end;
  - a schedule time inside the span dropped;
  - a span past midnight;
  - `asked` running inside the span;
  - no span set, so the orchestrator runs as before.
- `flai test` passes on the paths it changed.

## Notes

flai has no local-time code yet: every schedule is UTC. Take the zone from `time.Local` at the point the span is judged, so a test can set it, and say so in the story's narrative under `## Decisions`.

### Reviewed by agent-S-0968

Two changes to the Work above:

- The frequency must survive a restart of flai serve (TH-1483). `reasonQueue` keeps the frequency and the time it last came round or was set, and `newOrchestrator` takes them up. A test has a `1d` schedule, with flai serve restarted partway, come round one day after its last time.
- A schedule whose every time in the next eight days falls inside the span comes round when the span ends, rather than never. A test covers `1d` set inside the span.

The zone is a field of the orchestrator, `time.Local` by default, so that a test sets its own and no global.
