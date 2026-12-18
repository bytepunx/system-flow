---
id: T-4267
type: task
nature: feature
title: A runbook says how to change each part of the story's agent, and the design and guides link it
status: backlog
parent: S-1007
owner: alex
created: 2026-12-17T21:14:49Z
updated: 2026-12-17T21:14:49Z
transitions: []
stream: S-1007
tags: [cli, template]
touches: [docs/operators/runbooks/change-the-story-agent.md, docs/operators/runbooks/README.md, docs/operators/index.md, design/system/strategic-agents.md, design/system/workflow-agents.md, docs/users/flai.md]
---
# T-4267 A runbook says how to change each part of the story's agent, and the design and guides link it

## Work

Write `docs/operators/runbooks/change-the-story-agent.md` on the model of `change-the-board.md`: one section each for what the agent is told and its additions, its sub-agents, what it may do, when it starts, its task loop, and a second story role, and how such a change is accepted and upgraded. List it in the runbooks README and in `docs/operators/index.md`'s Runbooks row. Write the overview in `design/system/strategic-agents.md` § Role files, `design/system/workflow-agents.md` § Today, and `docs/users/flai.md` § Who works a story: its agent, linking the runbook. Waits for no task: it shares no path with the test.

## Done when

- The runbook covers each part, the indexes list it, and the markdown lint and `flai check --strict` pass.

## Notes
