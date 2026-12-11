---
id: T-4021
type: task
nature: research
title: Record the operator's decision on the workflow agents at the end of the document
status: backlog
parent: S-0951
owner: alex
created: 2026-12-11T19:15:00Z
updated: 2026-12-11T19:15:00Z
transitions: []
stream: S-0951
tags: [cli]
touches: [design/system/workflow-agents.md]
after: [T-4020]
---
# T-4021 Record the operator's decision on the workflow agents at the end of the document

## Work

Once the operator answers the story's thread, write a Decision section at the end of `design/system/workflow-agents.md` with what they chose, the names, and the stories to build, citing the thread. Waits for T-4020, whose thread the decision answers.

## Done when

The Decision section records the operator's answer and the markdown tier passes under `flai test` on the document.

## Notes
