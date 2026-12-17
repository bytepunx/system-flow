---
id: T-4182
type: task
nature: remediation
title: Describe the start held for the HTTP MCP server in the design and the docs, and close I-0476
status: done
parent: S-0987
owner: alex
created: 2026-12-17T08:32:29Z
updated: 2026-12-17T09:23:08Z
transitions:
  - to: ready
    at: 2026-12-17T09:10:50Z
    by: system-flow
  - to: in-progress
    at: 2026-12-17T09:10:51Z
    by: system-flow
  - to: done
    at: 2026-12-17T09:23:08Z
    by: agent-S-0987
stream: S-0987
tags: [flai, docs]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0476-a-planner-start-that-falls-in-the-seconds-after-an-auto-upgrade-restart-fails.md]
after: [T-4178, T-4180]
usage:
  source: log
  seconds: 737
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 316
      output: 14800
      cache_read: 2792312
      cache_write: 151222
      cost: 1.7634
---
# T-4182 Describe the start held for the HTTP MCP server in the design and the docs, and close I-0476

## Work

Waits for T-4178 and T-4180: it describes the behaviour they build and closes the issue once the behaviour is in.

- In `design/system/strategic-agents.md` § In a container (S-0509), and in `design/system/flai-cli.md` where the start held for its agent image is described (ADR-0295 §5, S-0751, the container harness), say that a start whose harness reaches flai over HTTP, made while the project's HTTP MCP server is not running, as in the seconds after an auto-upgrade restart, is held, recorded `mcp_held`, and made once the server's state shows it running; past two minutes it fails with the words it failed with before. Say the assistant's turn still refuses at once. A planner run that fails past the bound keeps its item back for `planRetry`, as any failed run does: change nothing there.
- In `docs/operators/index.md`, in its container harness item, say that a start made while the project's HTTP MCP server is coming up waits for it, up to two minutes.
- In `docs/users/flai.md`, change only what the hold makes untrue; leave it if nothing is.
- Write each change in the present tense, with no reference to S-0987 or to stories still to come.
- Close the issue with `issue_close` on I-0476 with commit, naming the hold and its bound.

## Done when

- The design documents and the docs describe the hold, and `flai test` on those paths passes.
- I-0476 is closed, and its reason names what fixed it.

## Notes
