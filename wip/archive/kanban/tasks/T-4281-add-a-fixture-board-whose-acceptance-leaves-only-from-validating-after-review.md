---
id: T-4281
type: task
nature: improvement
title: Add a fixture board whose acceptance leaves only from validating after review, and the role helpers the passes read
status: done
parent: S-1011
owner: alex
created: 2026-12-18T00:12:48Z
updated: 2026-12-18T18:22:33Z
transitions:
  - to: ready
    at: 2026-12-18T18:03:08Z
    by: agent-S-1011
  - to: in-progress
    at: 2026-12-18T18:03:09Z
    by: agent-S-1011
  - to: done
    at: 2026-12-18T18:22:33Z
    by: agent-S-1011
stream: S-1011
tags: [cli]
touches: [flai/internal/workflow/testdata/validating-board.md, flai/internal/workflow/review.go, flai/internal/workflow/review_test.go]
usage:
  source: log
  seconds: 1164
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 134
      output: 7507
      cache_read: 1566699
      cache_write: 86278
      cost: 0.9598
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 6
          cache_read: 15719
          cache_write: 569
          cost: 0.006
---
# T-4281 Add a fixture board whose acceptance leaves only from validating after review, and the role helpers the passes read

## Work

- List the comparisons again: `grep -rn 'workitem\.Review\b' flai --include='*.go'` outside `flai/internal/workitem` and tests. Record the list in the narrative's `## Decisions`.
- Write `flai/internal/workflow/testdata/validating-board.md`: the baseline board with a state `validating` of the `waiting` kind after `review`. `review` stays of the `waiting` kind. The transition with the `accept` effect leaves from `validating` alone. Give `review` a move to `validating`, and give each of `review` and `validating` a `send-back` transition to `in-progress`. Follow S-1008's ADR for anything it decides about the lane's shape. Say in the file's body what it is for, as `e2e-board.md` does.
- Add to `review.go` only what the later tasks need and the file lacks. The likely one is the states a story's agent may run in, for `cmd/image.go`: those of the `active` or `waiting` kind and those the pull takes from. Name each by its role, never by a state's name.
- In `review_test.go`, load the fixture and show that `AcceptFrom(story)` is `[validating]`, that `AwaitsAcceptance(story, "review")` is false, and that it is true for `validating`. Show each new helper on the fixture and on the baseline.

This task waits for no other: the tasks after it read the fixture and the helpers.

## Done when

- The fixture loads without a finding of the workflow rules.
- `review_test.go` passes, and `flai test flai/internal/workflow` passes.
- The baseline's answers from every helper in `review.go` are unchanged.

## Notes
