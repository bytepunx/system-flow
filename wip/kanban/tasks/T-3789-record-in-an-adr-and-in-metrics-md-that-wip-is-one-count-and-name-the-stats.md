---
id: T-3789
type: task
nature: remediation
title: Record in an ADR and in metrics.md that WIP is one count and name the stats report's top-level keys
status: done
parent: S-0892
owner: alex
created: 2026-12-08T09:05:36Z
updated: 2026-12-08T10:27:43Z
transitions:
  - to: ready
    at: 2026-12-08T10:22:53Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T10:22:53Z
    by: system-flow
  - to: done
    at: 2026-12-08T10:27:43Z
    by: agent-S-0892
stream: S-0892
tags: [docs, metrics]
touches: [design/system/metrics.md, design/adrs/README.md, design/adrs/0343-metrics-md-defines-wip-as-the-one-count-flai-stats-reports-and-names-the-stats.md]
usage:
  source: log
  seconds: 290
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 54
      output: 12000
      cache_read: 2519351
      cache_write: 102688
      cost: 1.3873
---
# T-3789 Record in an ADR and in metrics.md that WIP is one count and name the stats report's top-level keys

## Work

`design/system/metrics.md` is the contract between `flai stats` and the dashboard, and CLAUDE.md says it changes only with an ADR. Waits for no task: the test task reads this file after it.

- Write a short ADR with `flai adr new` saying that metrics.md defines WIP as the count `flai stats` reports (`Summary.WIP`, `json:"wip"`, in `flai/internal/metrics/metrics.go`), not a series, and that § Aggregates names the report's top-level JSON keys. Accept it with `flai adr accept`; `flai` regenerates `design/adrs/README.md`.
- In § Aggregates, near line 45, define WIP as that one count, unless the dashboard draws a WIP series of its own from another field: read `flaiover/src/lib/viz/` first and say so in the ADR either way.
- Name each top-level key of `metrics.Report` (`window_days`, `summary`, `groups`, `throughput`, `burnup`, `cfd`, `aging`) in backticks beside the aggregate it carries, as the page already does for `summary.timers` and `groups[].timers`. Keep each heading the dashboard's `flaiover/src/lib/viz/explain.test.ts` reads.

Bump the page's `updated`.

## Done when

- The ADR is accepted, and the page links it.
- The page defines WIP as `flai stats` emits it and names every top-level key of `metrics.Report` in backticks.
- `explain.test.ts` and the markdown lint pass.

## Notes
