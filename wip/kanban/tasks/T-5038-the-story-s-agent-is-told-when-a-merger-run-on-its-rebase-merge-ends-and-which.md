---
id: T-5038
type: task
nature: remediation
title: The story's agent is told when a merger run on its rebase merge ends, and which blocks it left
status: backlog
parent: S-1165
owner: alex
created: 2027-01-02T11:56:12Z
updated: 2027-01-02T11:56:12Z
transitions: []
stream: S-1165
tags: [cli]
touches: [flai/internal/serve/agent_events.go, flai/internal/serve/agent_events_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, design/system/agent-narrative.md]
after: [T-5036]
---
# T-5038 The story's agent is told when a merger run on its rebase merge ends, and which blocks it left

## Work

It waits for T-5036, whose ADR says what the event holds. It shares no file with T-5037 and T-5039, so the three can run together.

Today a merger run's `agent` event names the role `merger` and no story, whatever it was started for, so the agent of a story in progress, whose sync told it to leave the conflicting paths alone, never learns that the run on its own merge ended with blocks open.

- **On the story.** In `flai/internal/serve/agent_events.go`, `runConcerns` puts a merger run that records a story as its `Merge` on that story, with role `merge`, as an analyzer run a formula's instance started is on the instance. A run on a template upgrade session stays on no item.
- **What it left.** When such a run ends, `appendAgentEnd` adds to the event's `why` what is left of the story's open merge: each file with its blocks that have no decision, which the story's agent settles with `flai upgrade resolve --story S-nnnn`, and each with blocks left open with a note, which wait for the operator. Once every file is approved, it says that the story's next `flai stream sync` continues the rebase. `unsettledFiles` in `mergestall.go` reads the same blocks: call it, or read them as it does.
- **What agents are told.** Say in `eventKindsDescription` in `flai/internal/mcpserver/server.go`, and under the `agent` kind in `design/system/agent-narrative.md`, that a merger run on a story's rebase merge is an event on that story, and that the story's own agent acts on it rather than letting it pass.

No message or thread is opened: a story waiting before the validating lane has its stalled merge handed over already (ADR-0428).

## Done when

- [ ] A test shows that a run that ends with blocks undecided gives an `agent` event on the story, with role `merge`, whose `why` names the files and how many blocks are left, and that the story's agent gets it in its inbox.
- [ ] Tests cover the other ends: every file approved; only blocks left open with a note; a run that failed or was stopped, whose own reason stays in the `why`; and no open merge, or one that cannot be read, where the event is still written with the run's own reason.
- [ ] A run on a template upgrade session gives the event it gives today.
- [ ] The tool description and `design/system/agent-narrative.md` say so, and `flai test` passes on the changed paths.

## Notes
