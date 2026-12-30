---
id: T-4700
type: task
nature: remediation
title: The story's editor shows each sub-agent role's options and removes them
status: done
parent: S-1091
owner: alex
created: 2026-12-30T12:37:39Z
updated: 2026-12-30T13:27:48Z
transitions:
  - to: ready
    at: 2026-12-30T13:17:18Z
    by: agent-S-1091
  - to: in-progress
    at: 2026-12-30T13:17:20Z
    by: agent-S-1091
  - to: done
    at: 2026-12-30T13:27:48Z
    by: agent-S-1091
stream: S-1091
tags: [dashboard]
touches: [flaiover/src/lib/agent.ts, flaiover/src/lib/agent.test.ts, flaiover/src/lib/components/ItemEditor.svelte, flaiover/src/lib/components/ItemEditor.svelte.test.ts]
after: [T-4698]
usage:
  source: log
  seconds: 628
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 192
      output: 13237
      cache_read: 1542057
      cache_write: 192297
      cost: 1.6709
---
# T-4700 The story's editor shows each sub-agent role's options and removes them

## Work

Waits for T-4698, which decides that the operator repairs a story in its editor. `ItemEditor.svelte` passes the story's roles through a save unchanged (`agentFrom`), and shows none of them. So a story that copied a refused role option can be put right only in a shell, with `flai edit S-nnnn --role-config explore.effort=`.

- When the story's agent has a role with options, show each such role with its options below `AgentFields`, and a control that removes them.
- Removing them keeps the role's harness and model. A role left with nothing is dropped, since flai refuses a role that sets nothing.
- The save goes through `item.edit` as today, with the item's hash, and flai's refusal shows where the editor shows one now.
- A story with no role options looks as it does today. Adding a role's options stays out of the editor.

It changes no file under `flai/`, so it can run beside the harness task.

## Done when

- Tests cover options removed and saved with the role's model kept, a role that only held options dropped whole, and a story with no role options, which shows nothing new.
- Tests cover a save flai refuses and a save that meets a change made meanwhile. Each keeps what the operator chose and says why.
- The control has a name a screen reader reads, and works from the keyboard.

## Notes
