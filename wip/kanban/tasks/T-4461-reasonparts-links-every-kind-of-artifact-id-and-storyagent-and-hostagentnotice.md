---
id: T-4461
type: task
nature: improvement
title: reasonParts links every kind of artifact ID, and StoryAgent and HostAgentNotice draw its parts
status: done
parent: S-1049
owner: alex
created: 2026-12-23T05:55:17Z
updated: 2026-12-30T08:16:32Z
transitions:
  - to: ready
    at: 2026-12-30T08:11:40Z
    by: agent-S-1049
  - to: in-progress
    at: 2026-12-30T08:11:40Z
    by: agent-S-1049
  - to: done
    at: 2026-12-30T08:16:32Z
    by: agent-S-1049
stream: S-1049
tags: [dashboard]
touches: [flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts]
after: [T-4460]
usage:
  source: log
  seconds: 292
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 36
      output: 241
      cache_read: 1457383
      cache_write: 57179
      cost: 0.6275
  strategic:
    - kind: orchestrator
      seconds: 37
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 57
          cache_read: 361570
          cache_write: 32944
          cost: 0.1485
        - model: claude-opus-5-6
          input: 4
          output: 52
          cache_read: 198654
          cache_write: 30136
          cost: 0.2891
---
# T-4461 reasonParts links every kind of artifact ID, and StoryAgent and HostAgentNotice draw its parts

## Work

Criteria 3 and 4 for reasons. It waits for T-4460, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's module.

- `reasonParts` splits on `splitIds` in place of its own `\bS-\d+\b`, and keeps its log paths and `/settings/<slug>` links. `storyID` stays: `holdWaitsFor` and `waitingReasons` read it.
- `StoryAgent.svelte` and `HostAgentNotice.svelte` draw each ID part with `IdLink`.

## Done when

- Unit tests cover a reason with a `TH-` and an `ADR-` ID, a log path, and a settings link. Each component's test finds the links.
- Unit tests also find that an ID inside a repository path stays in its text, and that a reason with no ID, page, or log is one text part.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. planner-S-1049 added the second item of Done when, as approved on TH-1730.
