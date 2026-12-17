---
id: T-4223
type: task
nature: feature
title: The chat's messages use the chat's width, with a small indent to tell the operator's from the assistant's
status: done
parent: S-0996
owner: alex
created: 2026-12-17T20:52:18Z
updated: 2026-12-17T20:56:01Z
transitions:
  - to: ready
    at: 2026-12-17T20:52:42Z
    by: agent-S-0996
  - to: in-progress
    at: 2026-12-17T20:54:47Z
    by: agent-S-0996
  - to: done
    at: 2026-12-17T20:56:01Z
    by: agent-S-0996
stream: S-0996
tags: []
touches: [flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/system/flaiover-dashboard.md]
after: [T-4222]
usage:
  source: log
  seconds: 74
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 12
      output: 1975
      cache_read: 1255780
      cache_write: 34217
      cost: 0.5644
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 10
          cache_read: 31045
          cache_write: 847
          cost: 0.0116
---
# T-4223 The chat's messages use the chat's width, with a small indent to tell the operator's from the assistant's

## Work

Each message in `AssistantChat.svelte` is capped at `max-w-prose`, so on a wide chat the operator's sit far right and the assistant's far left with a wide gap beside each. Let a message take the chat's width but for a small indent on the side away from its author: the assistant's replies flush left, the operator's flush right, each indented from the other side by a fixed small step from `sm`. Test in `AssistantChat.svelte.test.ts` that no message is capped at the reading width and that each kind keeps its indent. Say so in `design/system/flaiover-dashboard.md` under the Assistant page's chat. Waits for T-4222, which changes the same design document.

## Done when

- No chat message carries `max-w-prose`; the assistant's replies indent on the right and the operator's on the left, by the same small step.
- The component test checks it and passes with `flai test`.
- The design's chat item says how messages use the width.

## Notes
