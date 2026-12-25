---
id: T-4455
type: task
nature: improvement
title: The dashboard design and the operators guide say the guard holds the shell list and the code together
status: done
parent: S-1047
owner: alex
created: 2026-12-23T04:03:14Z
updated: 2026-12-25T08:26:40Z
transitions:
  - to: ready
    at: 2026-12-25T07:00:14Z
    by: agent-S-1047
  - to: in-progress
    at: 2026-12-25T08:26:33Z
    by: agent-S-1047
  - to: done
    at: 2026-12-25T08:26:40Z
    by: agent-S-1047
stream: S-1047
tags: [docs]
touches: [design/system/flaiover-dashboard.md, docs/operators/index.md]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1
      output: 537
      cache_read: 74647
      cache_write: 4890
      cost: 0.0526
---
# T-4455 The dashboard design and the operators guide say the guard holds the shell list and the code together

## Work

Criteria 3 and 5. It waits for nothing: the guards' rules and findings are settled.

- `design/system/flaiover-dashboard.md`, the actions section: the two tests, what each checks, and how a failure is settled.
- `docs/operators/index.md`, the introduction to [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell): a step added to the code with no button needs its row here, and the tests check it; a row names its command in backticks in its first column, whole, down to the subcommand.
- The rows the guards need to pass on the tree: commands added to the rows that already cover their step, a row for the agent start, restart, and commit refusals S-1056 converts, and a row with its issue for each gap the guards found.

## Done when

- Both documents say what the tests do.
- `flai check --strict` and the markdown lint pass.

## Notes

Drafted by planner-E-0043. agent-S-1047 took out its after on T-4453 and T-4454 and gave them after on it instead: the guards pass on the tree only once its rows land, and the rule they settle is known now.
