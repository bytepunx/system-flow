---
id: T-4162
type: task
nature: remediation
title: flai agent set and clear keep a mid-file agent block in place, tested through the command
status: done
parent: S-0994
owner: alex
created: 2026-12-17T08:31:10Z
updated: 2026-12-17T14:19:21Z
transitions:
  - to: ready
    at: 2026-12-17T14:19:16Z
    by: agent-S-0994
  - to: in-progress
    at: 2026-12-17T14:19:18Z
    by: agent-S-0994
  - to: done
    at: 2026-12-17T14:19:21Z
    by: agent-S-0994
stream: S-0994
tags: [flai, manifest]
touches: [flai/cmd/agent_test.go]
after: [T-4157]
usage:
  source: log
  seconds: 3
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 758
      cache_read: 510712
      cache_write: 14434
      cost: 0.2328
---
# T-4162 flai agent set and clear keep a mid-file agent block in place, tested through the command

## Work

Second layer: it waits for T-4157, whose `WriteAgent` the command calls.

Add a test to `flai/cmd/agent_test.go` that runs `flai agent set --model` with the model the manifest already names, then with a new one, then `flai agent clear`, on a scratch `system-flow.yaml` whose `agent:` block sits between two top-level keys with comments on and around it, as I-0468's instance did.

## Done when

- The test passes: the same model exits 0 and leaves the manifest as it was; a new model changes only the `model:` line; `clear` removes the block and keeps the keys and comments around it where they were.
- `flai test flai/cmd/agent_test.go` passes.

## Notes
