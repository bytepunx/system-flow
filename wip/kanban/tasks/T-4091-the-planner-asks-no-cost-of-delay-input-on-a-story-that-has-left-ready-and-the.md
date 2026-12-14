---
id: T-4091
type: task
nature: remediation
title: The planner asks no cost of delay input on a story that has left ready, and the orchestrator resolves such a question
status: done
parent: S-0962
owner: alex
created: 2026-12-14T20:38:05Z
updated: 2026-12-14T21:41:00Z
transitions:
  - to: ready
    at: 2026-12-14T21:28:41Z
    by: system-flow
  - to: in-progress
    at: 2026-12-14T21:28:41Z
    by: system-flow
  - to: done
    at: 2026-12-14T21:41:00Z
    by: agent-S-0962
stream: S-0962
tags: [flai, template]
touches: [design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, design/workflows/roles/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/baseline/orchestrator.md, flai/internal/roles/start_test.go, flai/internal/harness/harness_test.go]
usage:
  source: log
  seconds: 739
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 64
      output: 332
      cache_read: 2846900
      cache_write: 194754
      cost: 1.2201
---
# T-4091 The planner asks no cost of delay input on a story that has left ready, and the orchestrator resolves such a question

## Work

Change the planner's role file, in its three copies kept in step: `design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, and the baseline flai embeds, `flai/internal/roles/baseline/planner.md`. In its `start` and in the body's step 5, the rule "when an input the operator owns is missing, ask" gains an exception. Before asking for a cost of delay input, the planner reads the story's status with `item_get`. It asks only while the story is in the backlog or ready. On a story that has left ready it asks nothing, writes no value, and records under `### Planning` that the story is under way, so a value would order nothing.

Change the orchestrator's role file, in its three copies, where it settles a story planner's threads under `plan_backlog_stories`. A cost of delay question on a story that has left ready is answered with a reply that the figure orders nothing now. The orchestrator then resolves the thread, setting no input. Today it escalates such a question as "a cost of delay input other than a backlog story's first", which is what kept TH-1445 open and S-0940 in review.

Update the tests that assert the role files' text: `flai/internal/roles/baseline_test.go` (`TestBaselineIsTheTemplatesRoles`), and any assertion in `flai/internal/roles/start_test.go` or `flai/internal/harness/harness_test.go` that quotes the changed sentences. Add an assertion that the rendered planner start prompt carries the new rule.

Waits for nothing: it changes no file the `flai cod` task changes, and states the rule in its own words. Its wording may name what `flai cod` says once that task lands.

## Done when

- The planner's three role files say to ask for a cost of delay input only on a story in the backlog or ready, and what to do instead on one that has left ready.
- The orchestrator's three role files say to resolve a story planner's cost of delay question on a story that has left ready, setting nothing.
- The three copies of each file agree, and `flai test flai/internal/roles flai/internal/harness` passes.

## Notes
