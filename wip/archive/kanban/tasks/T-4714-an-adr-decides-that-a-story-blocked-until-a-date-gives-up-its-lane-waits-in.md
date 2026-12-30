---
id: T-4714
type: task
nature: improvement
title: An ADR decides that a story blocked until a date gives up its lane, waits in ready, and is unblocked by flai serve when the date comes
status: done
parent: S-1094
owner: alex
created: 2026-12-30T12:52:43Z
updated: 2026-12-30T13:21:47Z
transitions:
  - to: ready
    at: 2026-12-30T13:15:27Z
    by: agent-S-1094
  - to: in-progress
    at: 2026-12-30T13:15:28Z
    by: agent-S-1094
  - to: done
    at: 2026-12-30T13:21:47Z
    by: agent-S-1094
stream: S-1094
tags: [cli]
touches: [design/adrs/README.md, design/adrs/0418-a-story-blocked-until-a-date-gives-up-its-lane-and-waits-in-ready-and-flai.md, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server.go, flai/internal/workitem/hold_test.go]
usage:
  source: log
  seconds: 379
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 86
      output: 3359
      cache_read: 748159
      cache_write: 29615
      cost: 0.4535
    - model: claude-sonnet-5-6
      input: 38
      output: 17201
      cache_read: 1319247
      cache_write: 165511
      cost: 0.7178
---
# T-4714 An ADR decides that a story blocked until a date gives up its lane, waits in ready, and is unblocked by flai serve when the date comes

## Work

First, since every other task builds what it decides. I-0512 recommends no solution. Write the ADR with `flai adr new`, from the issue's instance, TH-1550, and any answer on the plan's thread, which stands over this proposal:

1. **The command.** `flai block <story> --until <date> --reason "<why>"` takes a UTC date, `2027-01-04`, read as its midnight, or an RFC 3339 time. It takes stories alone.
2. **The lane is given up.** On a story in a state of the active kind, the block and a move back to the state the pull takes from, `ready` on the baseline, are one write. The story keeps its branch, worktree, narrative, and tasks. In any other open state the block is written and the story stays where it is, so a backlog or ready story can be dated before it ever starts.
3. **The date is in the reason.** The interval's reason is `until <RFC 3339 time>: <why>`, in one exact form that flai writes and reads back, as `awaiting the operator on TH-nnnn` is (ADR-0205). It adds no front-matter key. An older flai reads it as a block written by hand and keeps it.
4. **The date clears it.** `flai serve` closes the interval at its first look at or after the date, at that look's time. The story is then an ordinary ready story: it starts in pull order, once nothing holds it and a lane is free. A project without `flai serve` runs `flai unblock`.
5. **A block without a date is unchanged.** The story keeps its column and its lane.

Weigh these alternatives in the record:

- Leaving the story in progress and not counting it to the limit: the limit is breached when its date comes.
- A front-matter key of its own for the date: an older flai drops a key inside `blocked` when it writes, and a changed fields file raises `flai.minimum`.
- A `waiting` state on the board: ADR-0004 rejected a blocked state, and every project's workflow file would need it.
- A rule in the conventions alone, to move the story back by hand: someone must still unblock it on the day.
- Raising the in-progress limit: the lane is still held.

## Done when

- An accepted ADR records the five decisions and the alternatives, says it refines ADR-0004, ADR-0055, and ADR-0205, and carries topics.
- It says what happens when the date has passed already, when a task of the story is in progress, when a thread on the story awaits the operator, when the workflow has no move back to the pull's state or a rule refuses it, when `flai serve` was down on the date, and to a kluster namespace the story holds, which a move back to ready tears down.
- It says that a dated story counts to the ready limit, and goes last in the pull order as any story moved back does.
- `design/adrs/README.md` lists it, written by flai, and `flai check --strict` is clean for the story.

## Notes
