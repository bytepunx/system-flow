---
id: T-4027
type: task
nature: feature
title: "Write the ADR for the operator's assistant: its role file, its conversations, its permissions, and its host action"
status: backlog
parent: S-0953
owner: alex
created: 2026-12-11T19:15:36Z
updated: 2026-12-11T19:15:36Z
transitions: []
stream: S-0953
tags: [cli]
touches: [design/adrs/README.md]
---
# T-4027 Write the ADR for the operator's assistant: its role file, its conversations, its permissions, and its host action

## Work

Write an ADR with `flai adr new` that decides the assistant: a built-in role, `assistant`, whose baseline definition flai carries and whose project text below the marker of `design/workflows/roles/assistant.md` is added to its prompt (ADR-0250); conversations kept in `flai serve`'s state folder per project, outside the repository and every container's mounts (ADR-0348); one turn per message, resuming the conversation's harness session; a per-run credential that acts with the operator's permissions and what `flai guard` still refuses it; its agent block with harness, model, options, and `enabled`; and the host action it runs behind, `assistant`, off by default. The code tasks implement it.

## Done when

The ADR is written, accepted in the story's branch, and indexed, and it answers each point above.

## Notes
