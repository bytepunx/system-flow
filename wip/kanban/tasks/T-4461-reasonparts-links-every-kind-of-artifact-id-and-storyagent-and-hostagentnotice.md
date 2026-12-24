---
id: T-4461
type: task
nature: improvement
title: reasonParts links every kind of artifact ID, and StoryAgent and HostAgentNotice draw its parts
status: backlog
parent: S-1049
owner: alex
created: 2026-12-23T05:55:17Z
updated: 2026-12-23T07:11:25Z
transitions: []
stream: S-1049
tags: [dashboard]
touches: [flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts]
after: [T-4460]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 18
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 57
          cache_read: 361570
          cache_write: 32944
          cost: 0.1485
---
# T-4461 reasonParts links every kind of artifact ID, and StoryAgent and HostAgentNotice draw its parts

## Work

Criteria 3 and 4 for reasons. It waits for nothing in this story; the story waits for S-1048's module.

- `reasonParts` splits on `splitIds` in place of its own `\bS-\d+\b`, and keeps its log paths and `/settings/<slug>` links. Its `storyID` regex goes if nothing else reads it.
- `StoryAgent.svelte` and `HostAgentNotice.svelte` draw each ID part with `IdLink`.

## Done when

- Unit tests cover a reason with a `TH-` and an `ADR-` ID, a log path, and a settings link. Each component's test finds the links.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044.
