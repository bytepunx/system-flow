---
id: T-4653
type: task
nature: feature
title: wait_for_events tells a story's agent to end only for what its role's trigger starts it again on
status: backlog
parent: S-1003
owner: alex
created: 2026-12-29T23:03:10Z
updated: 2026-12-31T23:13:16Z
transitions: []
stream: S-1003
tags: [cli]
touches: [flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, design/system/flai-cli.md]
after: [T-4251]
---
# T-4653 wait_for_events tells a story's agent to end only for what its role's trigger starts it again on

## Work

`endWhy` in `flai/internal/mcpserver/server.go` answers `wait_for_events` with `end: true` when a story's agent has only its own open question, or a conversation awaiting another story's reply, left. It says `flai serve` starts the agent again on the answer or the reply. With a project's `story.md` that leaves out the thread or the message entry, that is no longer true: the agent would end and never start again.

Read the project's story role, else the baseline, from the same copy `flai serve` reads in T-4252, the one S-0997's ADR names. Two copies could tell an agent to end that `flai serve` then does not start again. Count an open question toward the end only while the trigger names the thread entry, and an awaited conversation only while it names the message entry. When something it waits for would not start it again, keep the hold. Bring the tool's description in `server.go` and the `flai mcp` row of `design/system/flai-cli.md` in line.

Waits for T-4251, whose baseline entries and T-4250's judge it reads. It shares no path with T-4252, so the two run together.

## Done when

- With the baseline, every existing test of `end` passes unchanged.
- Tests cover a trigger without the message entry (a conversation alone keeps the hold), one without the thread entry (a question alone keeps the hold), and both waits open with only one entry named, which keeps the hold.
- A test covers a `story.md` that does not parse, which keeps the hold, since `flai serve` starts nothing from it.
- A test covers a copy of `story.md` changed in the story's worktree alone, which changes nothing, unless S-0997's ADR chooses the worktree's copy.

## Notes

- Added by planner-S-1003 on 2026-12-29. The comment on `endWhy` says "an agent told to end is one serve restarts", and this keeps that true.
- The copy, 2026-12-31: T-4224 now recommends the main branch's, read with git, for every reader of the role file, as confirmed on TH-1534. TH-1535 confirmed that T-4252 and this task read the same one. S-0997's ADR decides. The server may serve a story's worktree, so do not read the file beside the item files it serves.
- `endWhy`'s text also says the agent starts again when a new message to its story comes. Say so only while the trigger names the message entry.
