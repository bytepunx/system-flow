---
id: T-4567
type: task
nature: improvement
title: The story agent's prompt asks for the verifier's review of every criterion before the move to review, and a test holds what follows an unmet one
status: done
parent: S-1069
owner: alex
created: 2026-12-28T20:02:13Z
updated: 2026-12-29T03:01:29Z
transitions:
  - to: ready
    at: 2026-12-29T02:28:50Z
    by: agent-S-1069
  - to: in-progress
    at: 2026-12-29T02:28:51Z
    by: agent-S-1069
  - to: done
    at: 2026-12-29T03:01:29Z
    by: agent-S-1069
stream: S-1069
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/mcpserver/criteria_test.go]
after: [T-4566]
usage:
  source: log
  seconds: 1958
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 665
      output: 19683
      cache_read: 4607116
      cache_write: 253097
      cost: 2.9813
---
# T-4567 The story agent's prompt asks for the verifier's review of every criterion before the move to review, and a test holds what follows an unmet one

## Work

Criteria 1 to 3, in the prompt and the tests. It waits for T-4566, whose convention text it must agree with. `harness_test.go` also reads the verifier's definition that T-4566 changes.

- `delegation` (`flai/internal/harness/harness.go`): the verifier gets the review of the diff against each criterion before every move to review, once the close-out has passed, and not only when the diff is large. The agent unticks each criterion the review finds unmet, then fixes it or asks for a waiver.
- `rules` (the same file): a criterion met only in part is not ticked. The agent works the rest, or asks the operator to waive the part.
- An agent told it has no sub-agents, or no verifier, checks each criterion against the diff itself, as T-4565's ADR says. A formula's instance is not asked for the review.
- When S-0998 has landed, the prompt's text is in the story role file, `flai/internal/roles/baseline/story.md` and its two copies, and not in `harness.go`. Change it there, record the golden prompts again, and widen this task's touches.
- In `flai/internal/mcpserver/criteria_test.go`, test what follows a review that finds a ticked criterion unmet, with the tools the agent uses.

## Done when

- Tests cover the success path: the prompt asks for the review, on the host and in a container. They also cover the failure paths:
  - a ticked criterion unticked with `criteria_tick` loses its evidence, and `item_move` then refuses review, naming it
  - ticked again with new evidence, or waived, it lets the move through
  - an agent with no verifier is told to check each criterion itself
- No sentence of the prompt still makes the review depend on the size of the diff.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1064.
