---
id: T-3895
type: task
nature: improvement
title: The awaits-orchestrator condition passes over a thread awaiting the operator whose newest entry is by neither a story's agent nor a planner, with a test that reproduces I-0445, and close I-0445
status: done
parent: S-0915
owner: alex
created: 2026-12-09T05:08:24Z
updated: 2026-12-09T05:57:06Z
transitions:
  - to: ready
    at: 2026-12-09T05:39:39Z
    by: agent-S-0915
  - to: in-progress
    at: 2026-12-09T05:39:39Z
    by: agent-S-0915
  - to: done
    at: 2026-12-09T05:57:06Z
    by: agent-S-0915
stream: S-0915
tags: [flai]
touches: [flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/threads/threads.go]
after: [T-3891]
usage:
  source: log
  seconds: 1047
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 45
      output: 10927
      cache_read: 2481413
      cache_write: 123944
      cost: 1.5274
---
# T-3895 The awaits-orchestrator condition passes over a thread awaiting the operator whose newest entry is by neither a story's agent nor a planner, with a test that reproduces I-0445, and close I-0445

## Work

Build the rule T-3891's ADR records.

- In `flai/internal/threads/threads.go`, export a helper that tells whether an author is one whose question the orchestrator may answer: a story's agent (the `storyAgent` pattern, `^agent-S-\d+$`) or a planner (`workitem.IsPlanner`). `(*Thread).OpenedByAgent` already joins the two for the opener; reuse its parts rather than a third copy of the pattern.
- Carry the newest entry's author on the thread occurrence: `occurrenceOf` in `flai/internal/serve/orchestrate_reasons.go` reads `e.By`, which `inbox.threadEvents` sets to the thread's `LastBy`, and the catch-up path (`catchUp` in `flai/internal/serve/orchestrate.go`, through `inbox.CatchUp`) gives the same events. Add the author to `roles.Occurrence` if it has no such field.
- In `flai/internal/roles/conditions.go`, make `awaits-orchestrator` hold when the thread awaits the orchestrator (`Awaits` is `you`), or awaits the operator and its newest entry's author passes the helper. Rewrite the condition's `Allows` text to say so.
- Tests. In `flai/internal/serve/starved_test.go` or `flai/internal/serve/orchestrate_reasons_test.go`, reproduce I-0445: a starved board whose thread gains an entry by `flai serve` queues no orchestrator reason, while a thread whose newest entry is by `agent-S-nnnn` or `planner-S-nnnn` and awaits the operator still does, and one that awaits the orchestrator still does whoever wrote last. Extend the `awaits-orchestrator` table in `flai/internal/roles/conditions_test.go` with the authors. Keep `TestThreeEventsInOneWindowStartOneRun` and `TestSummarizeAwaitingByTheRule` passing: `inbox.Summarize` is unchanged, so the thread still awaits the operator.
- Once `flai test` passes on the changed paths, close the issue with `flai issue close I-0445 --reason "<what fixed it>"`, naming the ADR, the condition, and the test. It writes the issue file and `design/issues/summary.md`.

Waits for T-3891, whose ADR settles which authors start the orchestrator.

## Done when

- An entry by `flai serve` on a thread that awaits the operator starts no orchestrator run, as the test that reproduces I-0445 shows.
- A thread whose newest entry is by a story's agent or a planner, or that awaits the orchestrator, still starts one, as the tests show.
- I-0445 is closed with a reason naming the fix.
- `flai test` passes on the changed paths.

## Notes
