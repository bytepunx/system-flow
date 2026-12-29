---
id: T-4553
type: task
nature: improvement
title: The flai and flaiover user guides say the operator's reply on a review thread sends the story back, and a resolve or a waiver does not
status: done
parent: S-1061
owner: alex
created: 2026-12-28T19:37:22Z
updated: 2026-12-28T21:29:33Z
transitions:
  - to: ready
    at: 2026-12-28T21:14:54Z
    by: agent-S-1061
  - to: in-progress
    at: 2026-12-28T21:14:54Z
    by: agent-S-1061
  - to: done
    at: 2026-12-28T21:29:33Z
    by: agent-S-1061
stream: S-1061
tags: [cli]
touches: [docs/users/flai.md, docs/users/flaiover.md]
after: [T-4513, T-4514]
usage:
  source: log
  seconds: 879
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 59
      output: 4272
      cache_read: 772979
      cache_write: 46779
      cost: 0.5079
---
# T-4553 The flai and flaiover user guides say the operator's reply on a review thread sends the story back, and a resolve or a waiver does not

## Work

The user guides describe the send back by hand (I-0397), so they also describe the send back by a reply. It waits for T-4513 and T-4514, so that it describes what they built. It shares no path with T-4515, and runs beside it.

- `docs/users/flai.md`, beside the paragraph on sending a story back yourself with `flai move`: a paragraph of its own. Your reply on an open thread on a story in review or in the validating lane, or on one of its tasks, sends the story back to in-progress as `flai`, and `flai serve` starts the story's agent on that thread. Say what happens when the story cannot be sent back, such as a blocked one, and when the agent is turned off.
- `docs/users/flaiover.md`, where it describes the review page and replying on a thread: the same, in a sentence or two, with a link to `flai.md`.
- Both say what sends nothing back: resolving a thread with no reply, waiving a criterion, and accepting the story. To accept a story with a finding on it, resolve the thread rather than reply on it.

## Done when

- Both guides describe the behaviour in the present tense, as T-4513 and T-4514 built it, with no forward reference to unstarted stories.
- `flai check --strict` and the markdown lint pass on them.

## Notes

Drafted by planner-S-1061.
