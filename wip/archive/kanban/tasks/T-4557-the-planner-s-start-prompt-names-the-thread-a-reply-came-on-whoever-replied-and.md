---
id: T-4557
type: task
nature: improvement
title: The planner's start prompt names the thread a reply came on, whoever replied and whoever asked for the run
status: done
parent: S-1063
owner: alex
created: 2026-12-28T19:46:19Z
updated: 2026-12-29T09:39:58Z
transitions:
  - to: ready
    at: 2026-12-29T09:25:11Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T09:25:11Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T09:39:58Z
    by: agent-S-1063
stream: S-1063
tags: [cli, template]
touches: [design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, flai/internal/roles/start.go, flai/internal/harness/harness_test.go, flai/internal/serve/plan_test.go, template/CHANGELOG.md]
usage:
  source: log
  seconds: 887
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 98
      output: 15640
      cache_read: 2377053
      cache_write: 167486
      cost: 1.6836
---
# T-4557 The planner's start prompt names the thread a reply came on, whoever replied and whoever asked for the run

## Work

Criterion 1, for what a planner is told. It waits for nothing. T-4523 waits for it, since both change `plan_test.go`, and so does T-4522, since both change `harness_test.go`.

The planner's role file says, when `.AskedOn` is set, that "the orchestrator asked" for the item to be planned again and that "the operator wrote" on the thread. T-4523 starts the planner with neither being true: the reply can be the orchestrator's, or flai serve's confirmation.

- Reword that sentence in `start` in the three copies of `planner.md`, so that it holds for both starts: the item was planned before, the thread has a reply since, and the planner reads it and plans what it asks for. When it asks for no change to the plan, the planner says so and ends.
- Say the same of `.AskedOn` in the two `README.md` tables and in the comment on it in `flai/internal/roles/start.go`.
- Add a line to `template/CHANGELOG.md`.

## Done when

- The three copies of `planner.md` agree.
- `harness_test.go` and `plan_test.go`, which pin the sentence today, pin the new one. A planner run with no thread keeps its prompt as it is.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1063.
