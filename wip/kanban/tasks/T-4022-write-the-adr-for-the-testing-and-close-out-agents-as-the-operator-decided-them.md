---
id: T-4022
type: task
nature: feature
title: Write the ADR for the testing and close-out agents as the operator decided them
status: backlog
parent: S-0952
owner: alex
created: 2026-12-11T19:15:06Z
updated: 2026-12-11T19:15:06Z
transitions: []
stream: S-0952
tags: [cli]
touches: [design/adrs/README.md]
---
# T-4022 Write the ADR for the testing and close-out agents as the operator decided them

## Work

Write an ADR with `flai adr new` that records the testing agent and the close-out agent as the Decision section of `design/system/workflow-agents.md` gives them: their names, what each is given and may change, where the workflow file names each, what `flai check` validates, how a run is recorded, and what a disabled agent does. Review this story's tasks against that decision before starting, and change them where it differs. The code tasks implement it.

## Done when

The ADR is written, accepted in the story's branch, and indexed, and it matches the recorded decision.

## Notes
