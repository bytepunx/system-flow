---
id: T-4602
type: task
nature: remediation
title: The story's agent is told where its waivers are and that a waived criterion needs no tick from it
status: done
parent: S-1074
owner: alex
created: 2026-12-28T23:52:38Z
updated: 2026-12-29T08:22:34Z
transitions:
  - to: ready
    at: 2026-12-29T08:11:04Z
    by: agent-S-1074
  - to: in-progress
    at: 2026-12-29T08:11:05Z
    by: agent-S-1074
  - to: done
    at: 2026-12-29T08:22:34Z
    by: agent-S-1074
stream: S-1074
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go]
usage:
  source: log
  seconds: 689
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 45
      output: 786
      cache_read: 421907
      cache_write: 10434
      cost: 0.1838
---
# T-4602 The story's agent is told where its waivers are and that a waived criterion needs no tick from it

## Work

The prompt tells a story's agent to ask the operator to waive a criterion it cannot verify, but not how it learns that the operator did. S-1056's agent judged that no waiver was recorded, and was about to ask again.

In `rules`, in `flai/internal/harness/harness.go`, add to the text on ticking criteria:

- The operator's waivers are in `waivers` of the flai MCP tool `item_get`, and beside each criterion in `flai criteria list`. The agent reads them there before it asks for a waiver, and when its thread is answered.
- A waived criterion needs no tick from the agent, and the agent does not ask for it again.

Keep the rest of the text as it is, and correct the function's comment. `rules` is part of every run that works a story, so one change reaches the first start, the resumed run, and the container.

If S-0998 has landed, this text lives in the story role's baseline file and its golden prompts instead: change it there and set this task's touches.

It waits for no other task: `flai criteria list` already names the waiver of an unticked criterion, and the task on `item_get` lands in the same story.

## Done when

- `TestThePromptSaysHowCriteriaAreTicked` finds both sentences in the first prompt and in the prompt of a run started on an answered thread.
- The sentences the test already pins are unchanged.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1074.
