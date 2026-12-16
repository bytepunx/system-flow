---
id: T-4108
type: task
nature: feature
title: Let the operator allow the assistant a permission for one message, from flai assistant send and the host API
status: done
parent: S-0970
owner: alex
created: 2026-12-16T01:51:13Z
updated: 2026-12-16T02:36:32Z
transitions:
  - to: ready
    at: 2026-12-16T02:19:32Z
    by: system-flow
  - to: in-progress
    at: 2026-12-16T02:19:32Z
    by: system-flow
  - to: done
    at: 2026-12-16T02:36:32Z
    by: agent-S-0970
stream: S-0970
tags: []
touches: [flai/internal/assistant/assistant.go, flai/internal/assistant/assistant_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/agents_start.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, flai/cmd/assistant.go, flai/cmd/assistant_test.go, flai/cmd/guard.go, flai/cmd/guard_test.go, flai/internal/assistant/store.go, flai/internal/manifest/manifest_roles.go]
after: [T-4107]
usage:
  source: log
  seconds: 1020
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5358
      output: 17230
      cache_read: 2070923
      cache_write: 140790
      cost: 1.9063
---
# T-4108 Let the operator allow the assistant a permission for one message, from flai assistant send and the host API

## Work

- Give `flai assistant send` a repeatable `--allow <permission>` and `assistant.send` an `allow` list, each refused for a name that is not one of the assistant's permissions, before anything is written.
- Carry what the operator allowed to the turn's process alone, in `FLAI_ALLOW`, which every other start drops from what it inherits, and have `flai guard` read it from the hook's own environment for the assistant.
- Answer the assistant's permissions, with which are on, from `assistant.list`, so that the dashboard can offer those that are off.

## Done when

- A permission allowed for a message holds for that message's turn and not the next, and the assistant's own shell cannot give it to itself.
- A turn with nothing allowed has no `FLAI_ALLOW`, whatever the process that starts it has.

## Notes
