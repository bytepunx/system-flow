---
id: T-4473
type: task
nature: improvement
title: A story agent's waits and the agent stop dialog link the thread and conversations they name
status: done
parent: S-1053
owner: alex
created: 2026-12-23T05:56:18Z
updated: 2026-12-30T10:06:54Z
transitions:
  - to: ready
    at: 2026-12-30T10:01:25Z
    by: agent-S-1053
  - to: in-progress
    at: 2026-12-30T10:01:27Z
    by: agent-S-1053
  - to: done
    at: 2026-12-30T10:06:54Z
    by: agent-S-1053
stream: S-1053
tags: [dashboard]
touches: [flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/AgentStopConfirm.svelte, flaiover/src/lib/components/AgentStopConfirm.svelte.test.ts]
after: [T-4472]
usage:
  source: log
  seconds: 327
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 31
      output: 10110
      cache_read: 1807593
      cache_write: 65140
      cost: 0.9904
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 12
          cache_read: 64867
          cache_write: 18470
          cost: 0.1048
---
# T-4473 A story agent's waits and the agent stop dialog link the thread and conversations they name

## Work

Criteria 3 and 7. It waits for T-4472, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1048's `IdLink`.

- `StoryAgent.svelte`: "It asked in TH-nnnn" links the thread, and each conversation the agent waits in links to `/messages#<id>`, one `IdLink` per conversation in place of the joined list.
- `AgentStopConfirm.svelte`: the thread the agent waits on links; the item it acts on stays text, as table F says. flai's refusal of the stop goes through S-1049's `LogText`. A new test file.

## Done when

- The tests find the thread link, each conversation link, and a link for an ID in a refused stop.
- Tests also cover an agent that waits with no thread named, which shows no link, and a refusal with no ID, which reads as it did.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. S-1049 changes `StoryAgent.svelte`'s reasons; this task changes its waiting lines.

Added by planner-S-1053 on 2026-12-29, approved on TH-1735: the second item of Done when.
