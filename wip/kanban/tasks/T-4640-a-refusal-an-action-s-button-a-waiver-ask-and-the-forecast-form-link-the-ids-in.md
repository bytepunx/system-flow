---
id: T-4640
type: task
nature: improvement
title: A refusal, an action's button, a waiver ask, and the forecast form link the IDs in flai's words
status: done
parent: S-1083
owner: agent
created: 2026-12-29T22:00:12Z
updated: 2026-12-30T11:07:09Z
transitions:
  - to: ready
    at: 2026-12-30T11:02:45Z
    by: agent-S-1083
  - to: in-progress
    at: 2026-12-30T11:02:45Z
    by: agent-S-1083
  - to: done
    at: 2026-12-30T11:07:09Z
    by: agent-S-1083
stream: S-1083
tags: [dashboard]
touches: [flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/Refusal.svelte.test.ts, flaiover/src/lib/components/ActionButton.svelte, flaiover/src/lib/components/ActionButton.svelte.test.ts, flaiover/src/lib/components/WaiverAsk.svelte, flaiover/src/lib/components/WaiverAsk.svelte.test.ts, flaiover/src/lib/components/ForecastEdit.svelte, flaiover/src/lib/components/ForecastEdit.svelte.test.ts]
usage:
  source: log
  seconds: 263
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-6
      input: 14
      output: 41
      cache_read: 2362613
      cache_write: 31820
      cost: 1.8651
---
# T-4640 A refusal, an action's button, a waiver ask, and the forecast form link the IDs in flai's words

## Work

Criteria 1, 2, and 5. It waits for nothing in this story; the story waits for S-1049's `LogText`.

- Draw flai's words with `LogText`: the refusal's message; the action's confirm question, running and done detail, and failure reason; a criterion's words, a waiver's reason, and the read error; the forecast's saved line, its error, and each finding's message. A finding's path, line, level, and rule stay text.
- Button labels stay text, and the `Follow it`, `See it`, and `Why` links stay as they are.

## Done when

- Each test finds a link for an ID in each text, covering a passed run, a failed run, a refusal with no buttons, and a waiver ask whose story could not be read. A text with no ID reads as it did.
- Tests also cover a run with no detail, a finding whose path holds an ID, which stays text, and a message that names a log path, which stays one log link.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. Changed by planner-S-1083 on 2026-12-30, as approved on TH-1741.
