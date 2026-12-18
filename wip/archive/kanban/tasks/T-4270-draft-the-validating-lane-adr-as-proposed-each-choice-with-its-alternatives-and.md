---
id: T-4270
type: task
nature: research
title: Draft the validating lane ADR as proposed, each choice with its alternatives and a recommendation, and ask the operator the open ones on one thread on S-1008
status: done
parent: S-1008
owner: alex
created: 2026-12-17T23:50:59Z
updated: 2026-12-18T00:38:22Z
transitions:
  - to: ready
    at: 2026-12-18T00:27:23Z
    by: agent-S-1008
  - to: in-progress
    at: 2026-12-18T00:27:23Z
    by: agent-S-1008
  - to: done
    at: 2026-12-18T00:38:21Z
    by: agent-S-1008
stream: S-1008
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md]
usage:
  source: log
  seconds: 658
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 106
      output: 38343
      cache_read: 7185657
      cache_write: 281862
      cost: 4.1826
---
# T-4270 Draft the validating lane ADR as proposed, each choice with its alternatives and a recommendation, and ask the operator the open ones on one thread on S-1008

## Work

This task waits for none: it is the story's first layer.

- Read what each choice rests on:
  - E-0041's Notes, the evidence for the lane;
  - ADR-0093, ADR-0173, ADR-0176, ADR-0225, ADR-0282, ADR-0301, ADR-0303, and ADR-0342;
  - the code in `flai/internal/workflow` (`review.go`, `runs.go`, `baseline/board.md`), `flai/internal/mergequeue` (`eligible.go`, `batch.go`, `land.go`), and `flai/internal/serve` (`autoresolve.go`, `mergequeue.go`, `statejob.go`);
  - the S-0815 example, `flai/cmd/testdata/e2e-suites-board.md`.
  Hand the wide search to the explorer.
- Write the ADR with `flai adr new`, status `proposed`. `flai adr new` names the file and writes the index, `design/adrs/README.md`. Its Context gives E-0041's evidence. A `### Choices for the operator` section numbers each of the eleven choices of criterion 1, as ADR-0301 did. Each gives the options, the recommendation, and why.
- Define rework for S-1009: list each event it counts. That means each rebase and re-verification of a story already waiting for acceptance, and each send-back out of the state the acceptance leaves from, by cause. Say what each event is read from: the serve journal, the merge queue's log, or the items' transitions.
- Add a `Which story builds what` table that maps each part to S-1009 through S-1014, as ADR-0301 §9 does.
- Open one thread on S-1008 with `thread_open`. Ask each choice the ADR cannot settle alone, numbered as in the ADR, with the recommendation first and the alternatives after, as TH-1198 did for ADR-0301. Then write the narrative's state and end, as for any question.

## Done when

- An ADR under `design/adrs/` has status `proposed`, and `design/adrs/README.md` lists it.
- The ADR has a numbered choice for each of criterion 1's eleven items. Each choice names its alternatives and a recommendation.
- One thread on S-1008 asks the operator each choice the ADR cannot settle alone, with the recommendation first.
- `flai check --strict` and the markdown lint pass on the ADR.

## Notes

- `flai adr new` numbers the file when it writes it, so its path is not in this task's touches. `task_done` widens the touches to it.
