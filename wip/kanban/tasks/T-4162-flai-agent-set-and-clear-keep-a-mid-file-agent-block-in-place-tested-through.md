---
id: T-4162
type: task
nature: remediation
title: flai agent set and clear keep a mid-file agent block in place, tested through the command
status: backlog
parent: S-0994
owner: alex
created: 2026-12-17T08:31:10Z
updated: 2026-12-17T08:31:10Z
transitions: []
stream: S-0994
tags: [flai, manifest]
touches: [flai/cmd/agent_test.go]
after: [T-4157]
---
# T-4162 flai agent set and clear keep a mid-file agent block in place, tested through the command

## Work

Second layer: it waits for T-4157, whose `WriteAgent` the command calls.

Add a test to `flai/cmd/agent_test.go` that runs `flai agent set --model` with the model the manifest already names, then with a new one, then `flai agent clear`, on a scratch `system-flow.yaml` whose `agent:` block sits between two top-level keys with comments on and around it, as I-0468's instance did.

## Done when

- The test passes: the same model exits 0 and leaves the manifest as it was; a new model changes only the `model:` line; `clear` removes the block and keeps the keys and comments around it where they were.
- `flai test flai/cmd/agent_test.go` passes.

## Notes
