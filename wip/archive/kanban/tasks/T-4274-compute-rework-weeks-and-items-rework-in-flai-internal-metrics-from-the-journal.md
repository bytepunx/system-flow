---
id: T-4274
type: task
nature: feature
title: "Compute rework.weeks[] and items[].rework in flai/internal/metrics from the journal, transitions, conflict log, and queue events"
status: done
parent: S-1009
owner: alex
created: 2026-12-18T00:02:09Z
updated: 2026-12-18T18:56:00Z
transitions:
  - to: ready
    at: 2026-12-18T18:07:50Z
    by: agent-S-1009
  - to: in-progress
    at: 2026-12-18T18:07:51Z
    by: agent-S-1009
  - to: done
    at: 2026-12-18T18:56:00Z
    by: agent-S-1009
stream: S-1009
tags: [cli]
touches: [flai/internal/metrics/rework.go, flai/internal/metrics/rework_test.go, flai/internal/metrics/metrics.go, flai/internal/metrics/closeouts.go, flai/internal/metrics/testdata/good.stats.golden.json, flai/internal/metrics/queue_test.go, flai/internal/metrics/testdata/windows.golden.json, flai/internal/statsread/testdata/good-report.json, flai/cmd/stats_test.go]
after: [T-4273]
usage:
  source: log
  seconds: 2889
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2715
      output: 44852
      cache_read: 11756030
      cache_write: 238123
      cost: 4.7109
---
# T-4274 Compute rework.weeks[] and items[].rework in flai/internal/metrics from the journal, transitions, conflict log, and queue events

## Work

Add `flai/internal/metrics/rework.go`, which computes the section as T-4273's ADR and `metrics.md` define it.

- Add `By` to `JournalEntry` in `closeouts.go`. The close-outs section stays as it is.
- Add to `Options` in `metrics.go` whatever the section reads beyond what it already carries: the whole journal (not only close-outs), the conflicts, and the queue events.
- Add `Rework *Rework` to the report under `rework`, and `rework` to each item of `items[]`.
- Compute it in its own goroutine in `sections`, as `closeOuts` is computed.
- Read the state the acceptance leaves from through `flai/internal/workflow` (S-0743's `review.go`), never by the name `review`.
- Leave out the values of a source that cannot be read, never writing 0 for them.

Test each line in `rework_test.go`:

- revalidations by who asked and by outcome, and jobs before the first passing verification left out;
- each send-back cause;
- `rework_seconds` up to the next entry into review;
- `job_seconds`;
- `repeated`;
- an event attributed to the week that holds it;
- a source that cannot be read.

Then write the stats golden again.

Waits for T-4273: the code follows the ADR's definitions and keys.

## Done when

- `flai test flai/internal/metrics` passes, the golden included.
- `flai stats --json` on a fixture repository carries `rework.weeks[]` with every key criterion 3 names, and `items[].rework` with criterion 4's.

## Notes
