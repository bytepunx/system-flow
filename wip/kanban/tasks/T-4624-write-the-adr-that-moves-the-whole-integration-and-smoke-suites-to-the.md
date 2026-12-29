---
id: T-4624
type: task
nature: improvement
title: Write the ADR that moves the whole integration and smoke suites to the validating lane and scopes the close-out's integration run
status: done
parent: S-1078
owner: alex
created: 2026-12-29T17:29:51Z
updated: 2026-12-29T20:02:48Z
transitions:
  - to: ready
    at: 2026-12-29T18:59:05Z
    by: agent-S-1078
  - to: in-progress
    at: 2026-12-29T18:59:06Z
    by: agent-S-1078
  - to: done
    at: 2026-12-29T20:02:48Z
    by: agent-S-1078
stream: S-1078
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md]
usage:
  source: log
  seconds: 3822
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 433
      output: 16552
      cache_read: 4232959
      cache_write: 110774
      cost: 2.0655
---
# T-4624 Write the ADR that moves the whole integration and smoke suites to the validating lane and scopes the close-out's integration run

## Work

It waits for nothing: the shape is in the story's Notes under Planning and in the operator's answers on the plan's thread. Write it with `flai adr new`, refining ADR-0312, ADR-0359, and ADR-0232. It records:

- the operator's decision of 2026-12-29, and why S-0722's reason for one core does not hold in a lane whose limit is 1;
- this repository's board: the move to review names its suites and gives no `when`, the move from review to `validate` names the same suites so that a close-out asked for in review does not run every suite, and the acceptance keeps `all` and its `when`;
- what that changes of ADR-0359 §4, which gave this repository's move to review `all` with `when`;
- the scoped tier, its own suite, and how an `all_only` tier with a placeholder is selected;
- the acceptance by hand from the lane, which needs the lane's suites passed at the story's head;
- why the acceptance does not list its suites: the lane's pull judges a story in review by that list, and would hold every story that has not run `integration` and `smoke`;
- that under a close-out the repository check is `flai verify`'s own `check` step and the markdown lint is the `markdown` tier, and `check.sh` and `lint-md.sh` run in the lane;
- the alternatives: a scoped tier without `all_only`, a new manifest key, every core in the lane, and the template following, which it does not.

Leave the measured figures to `workflow.md`.

## Done when

- The ADR is accepted, with topics, and is in the index.
- It states what holds of ADR-0359, ADR-0312, and ADR-0232 and what no longer does for this repository.
- `flai check --strict` and the markdown lint pass on it.

## Notes

The ADR's own file is not among the touches: its number and name are not known until `flai adr new` writes it, and `task_done` adds it.
