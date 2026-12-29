---
id: T-4563
type: task
nature: improvement
title: The story agent's prompt says a tick carries evidence, recorded again at the head after the close-out
status: done
parent: S-1064
owner: alex
created: 2026-12-28T19:58:48Z
updated: 2026-12-28T21:15:07Z
transitions:
  - to: ready
    at: 2026-12-28T20:31:37Z
    by: system-flow
  - to: in-progress
    at: 2026-12-28T20:31:37Z
    by: system-flow
  - to: done
    at: 2026-12-28T21:15:07Z
    by: agent-S-1064
stream: S-1064
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go]
after: [T-4527, T-4529]
usage:
  source: log
  seconds: 2610
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 108
      output: 12222
      cache_read: 2165120
      cache_write: 97114
      cost: 1.2207
---
# T-4563 The story agent's prompt says a tick carries evidence, recorded again at the head after the close-out

## Work

Criterion 2, in the prompt. It waits for T-4527, whose ADR it follows, and for T-4529, whose convention text it must agree with.

`flai serve` tells every story's agent to tick a criterion as soon as it has verified it, with its number alone. Once S-1064 lands, that tick is refused, so the prompt must say what to give.

- `rules` (`flai/internal/harness/harness.go`): a tick carries the commit, the files, and the test. After the close-out has passed, the agent records each criterion's evidence again at the head, then moves the story.
- `instance` (the same file), for a formula's instance: a step's criterion is ticked with the step's task.
- Leave the verifier's sentences to S-1069.
- When S-0998 has landed, the prompt's text is in the story role file, `flai/internal/roles/baseline/story.md` and its two copies, and not in `harness.go`. Change it there, record the golden prompts again, and widen this task's touches.

## Done when

- The prompt tests hold the new sentences, on the host and in a container, and for a formula's instance.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1064. Reworded for the split approved on TH-1666: T-4567 on S-1069 takes the verifier's part.
