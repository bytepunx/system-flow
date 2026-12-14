---
id: T-4090
type: task
nature: remediation
title: flai cod tells a story that has left ready that it needs no cost of delay input
status: done
parent: S-0962
owner: alex
created: 2026-12-14T20:37:57Z
updated: 2026-12-14T21:40:37Z
transitions:
  - to: ready
    at: 2026-12-14T21:28:40Z
    by: system-flow
  - to: in-progress
    at: 2026-12-14T21:28:40Z
    by: system-flow
  - to: done
    at: 2026-12-14T21:40:37Z
    by: agent-S-0962
stream: S-0962
tags: [flai]
touches: [flai/internal/planning/cod.go, flai/internal/planning/cod_test.go, flai/cmd/cod_test.go, docs/users/flai-reference.md, flai/cmd/cod.go]
usage:
  source: log
  seconds: 717
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 19
      output: 4188
      cache_read: 1516242
      cache_write: 44325
      cost: 0.6711
---
# T-4090 flai cod tells a story that has left ready that it needs no cost of delay input

## Work

Today `planning.CostOfDelayIn` refuses a story with no inputs, and no epic or an epic with neither inputs nor a value, by naming the `flai edit` flags that give the inputs. Those inputs are the operator's, so the planner asks for them on a thread. On S-0940, already in progress, that thread held the finished story in review for 11.7 h (I-0475).

Change that refusal for a story that has left ready: in progress, in review, or a workflow state between ready and done. Say that the story is under way, that a cost of delay orders only the stories that wait, and that it needs no input now. Name no `flai edit` flag for such a story. Keep the refusal as it is for a story in the backlog or ready, and for an epic. Judge "left ready" with the workflow's states (`flow`), not by status names alone, if the package already has a helper for it.

Add a test in `flai/internal/planning/cod_test.go` (`TestCostOfDelayRefusals`) that reproduces the case: a story in progress with no inputs and no epic is refused with the new words and without `--time-lost-per-cycle`. Cover a story in review, and a backlog story that still names the flags. Add a case to `flai/cmd/cod_test.go` (`TestCodCommand`) for the command's output.

Waits for nothing.

## Done when

- `flai cod` on a story in progress or in review with no inputs, and no epic value to share, says it needs no cost of delay input now, and names no `flai edit` flag.
- `flai cod` on a backlog or ready story, and on an epic, refuses as before.
- The new tests pass with `flai test flai/internal/planning flai/cmd`.

## Notes
