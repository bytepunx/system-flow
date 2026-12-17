---
id: T-4157
type: task
nature: remediation
title: WriteAgent rewrites the manifest's agent block where it stands and keeps its comments and those around it
status: done
parent: S-0994
owner: alex
created: 2026-12-17T08:31:04Z
updated: 2026-12-17T14:18:55Z
transitions:
  - to: ready
    at: 2026-12-17T13:59:29Z
    by: agent-S-0994
  - to: in-progress
    at: 2026-12-17T14:09:39Z
    by: agent-S-0994
  - to: done
    at: 2026-12-17T14:18:55Z
    by: agent-S-0994
stream: S-0994
tags: [flai, manifest]
touches: [flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go]
usage:
  source: log
  seconds: 556
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 7
      output: 1108
      cache_read: 746306
      cache_write: 21093
      cost: 0.3402
---
# T-4157 WriteAgent rewrites the manifest's agent block where it stands and keeps its comments and those around it

## Work

First layer: it waits for no task.

Write a test in `flai/internal/manifest/agent_test.go` that reproduces I-0468 before the fix: a manifest with a comment line above `agent:`, `agent:` in the middle with a comment on its line and on its `model:` line, and a comment line above the next top-level key, `planning:`. Run `WriteAgent` with the model it already has, then with a new model, then with nil.

Rewrite `WriteAgent` in `flai/internal/manifest/agent.go` to replace the block in place: `setKey(lines, []string{"agent"}, render, end)` with a render that returns `mapLines(mapField{key: "agent", fields: agentFields(a)}, indent, old)`, and an end that stops at the block's last indented line, so a top-level comment above the next key stays with that key. Remove the block with `removeKey` when `a` is empty after `keeping`. Keep `keeping` and `Validate` as they are. A manifest with no `agent:` block still gets it appended at the end.

## Done when

- The new test passes: the same model leaves the file byte for byte as it was; a new model changes the `model:` line alone and keeps its comment; nil removes the block and keeps the comment above `planning:`; the block stays between the keys it was between.
- `TestWriteAgentKeepsEverythingElse`, `TestWriteAgentKeepsTheImage`, `TestWriteAgentKeepsAutoRestarts`, and `TestWriteAgentKeepsEnabled` still pass.
- `flai test flai/internal/manifest/agent.go flai/internal/manifest/agent_test.go` passes.

## Notes
