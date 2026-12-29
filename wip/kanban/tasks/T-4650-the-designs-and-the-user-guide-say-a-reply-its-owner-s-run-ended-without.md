---
id: T-4650
type: task
nature: remediation
title: The designs and the user guide say a reply its owner's run ended without reading starts the owner again
status: backlog
parent: S-1081
owner: alex
created: 2026-12-29T22:00:57Z
updated: 2026-12-29T22:00:57Z
transitions: []
stream: S-1081
tags: [cli]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, design/system/workflow.md, docs/users/flai.md]
after: [T-4648, T-4649]
---
# T-4650 The designs and the user guide say a reply its owner's run ended without reading starts the owner again

## Work

Say which replies start the owner, as T-4648 and T-4649 built it, and link T-4645's ADR:

- `design/system/strategic-agents.md`, "A reply to its thread": the condition "No run on the item has ended since the reply" becomes that no run has read it.
- `design/system/flai-cli.md`, "Who owns a thread": what a reply starts, how flai knows a run had read it, and the fallback with no look on record.
- `design/system/workflow.md`, "An answered agent": "after its run ended" becomes after the run last read its inbox.
- `docs/users/flai.md`, the paragraphs on an answered agent and on a reply to the planner: the operator may reply while the agent runs, and the reply is not lost.

It waits for T-4648 and T-4649, whose behaviour it describes.

## Done when

- The four documents agree with the code and with each other, and none still says that only a reply after the run's end starts the owner.
- The markdown lint and `flai check --strict` pass.

## Notes
