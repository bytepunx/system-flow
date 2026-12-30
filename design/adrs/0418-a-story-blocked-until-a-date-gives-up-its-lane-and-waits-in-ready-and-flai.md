---
id: ADR-0418
title: "A story blocked until a date gives up its lane and waits in ready, and flai serve closes the block when the date comes"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0004, ADR-0055, ADR-0205]
topics: [workflow, orchestration, cli]
---

# ADR-0418 A story blocked until a date gives up its lane and waits in ready, and flai serve closes the block when the date comes

## Context

[I-0512](../issues/I-0512-a-story-blocked-on-a-date-keeps-its-in-progress-lane-until-the-date-comes-so-s.md) records S-1014, an experiment that had nothing to do until 2027-01-04 and blocked itself on 2026-12-19. A blocked story keeps its column ([ADR-0004](0004-workflow-states-and-transitions.md)), and `flai serve` counts every story in an active state against the limit. So S-1014 held one of two in-progress lanes, and S-1025 waited 6,472 s in ready behind it.

A block's reason is free text. Nothing in flai knows that a block ends on a date, so nothing ends it on the day. An operator can move the story back to ready by hand ([ADR-0055](0055-a-story-moves-back-one-column-from-ready-in-progress-review-or-cancelled-and.md)), as they did for S-1014 on 2026-12-30, but the block stays open until someone remembers it.

`flai serve` already writes and reads back one block by its reason alone, `awaiting the operator on TH-nnnn` ([ADR-0205](0205-flai-serve-reminds-the-operator-of-a-thread-that-awaits-them-past-threads.md) §5). It never starts a blocked story in ready.

## Decision

**A story that waits for a date is blocked with `flai block <story> --until <date>`, which gives up its lane by moving it back to ready, and `flai serve` closes the block when the date comes.** This refines ADR-0004, ADR-0055, and ADR-0205; the rest of each stands.

1. **The command.** `flai block <story> --until <date> --reason "<why>"` takes a UTC date, such as `2027-01-04`, read as its midnight, or an RFC 3339 time. It takes stories alone. A date that has passed, or is now, is refused: there is nothing to wait for.
2. **The lane is given up.** On a story in a state of the active kind, the block and the move back to the state the pull takes from, `ready` on the baseline, are one write. The story keeps its branch, worktree, narrative, and tasks. In any other open state the block is written and the story stays where it is, so a story in backlog or ready can be dated before it starts.
3. **The date is in the reason.** The interval's reason is `until <RFC 3339 time>: <why>`, the time in UTC to the second, in the one exact form flai writes and reads back. A reason that only resembles it names no date. No front-matter key is added, and an older flai reads the block as one written by hand and keeps it.
4. **The date clears it.** `flai serve` closes the interval at its first look at or after the date, at that look's time, whether or not the `agent` host action is on. The story is then an ordinary ready story: it starts in pull order, once nothing holds it and a lane is free. Without `flai serve`, someone runs `flai unblock`. `flai unblock` also ends the wait early.
5. **A block without a date is unchanged.** The story keeps its column and its lane.

What follows in each case:

- **The workflow has no move from the story's state to the pull's, the move is not the caller's to make, or one of its rules refuses it.** The command is refused with that reason, and nothing is written.
- **The story is blocked already.** The command is refused, naming the block, save for `flai serve`'s own awaiting block. That one is closed in the same write and the dated one opened, since `flai serve` writes it within a minute of any question and would otherwise keep the lane. The thread stays open and still awaits the operator. Its answer starts nothing before the date.
- **A task of the story is in progress.** It stays so. The agent that takes the story up again goes on from the narrative.
- **`flai serve` was down on the date.** Its first look after it starts closes the block.
- **The story holds a kluster namespace.** The move back to ready tears it down, as any such move does ([ADR-0254](0254-flai-runs-one-kluster-per-project-from-the-config-its-manifest-s-kluster-block.md)). The agent deploys again when it resumes.
- **The story's agent's run ends under the dated block.** The run has worked, and says the date it waits for. It is not shown as failed.

## Consequences

- A wait for a date holds no lane, and nobody has to remember the day.
- "An item never leaves its column because of a block" has one exception, a dated block. The design, the conventions, and the guides say so.
- A dated story counts to the ready limit, and goes last in the pull order as any story moved back to ready does. On a busy board it starts later than its date.
- Its agent starts in a new session, so it must commit and write the narrative's state before it blocks the story.
- The story's cycle time goes on counting from its first start, and the wait counts as blocked time and as time in ready.
- Blocked stories waiting in ready become common, so `wait_for_work` passes over them, as `flai serve` does.
- The dashboard shows the date with no change, since it shows the reason. It offers no field to set one.

## Alternatives considered

- **Leave the story in progress and do not count it to the limit.** The limit is breached on the day its date comes.
- **A front-matter key for the date.** An older flai drops a key it does not know inside `blocked` when it writes the item, and a new field raises the project's `flai.minimum`.
- **A `waiting` state on the board.** ADR-0004 rejected a blocked state, and every project's workflow file would need the new one.
- **A rule in the conventions alone, to move the story back by hand.** Someone must still unblock it on the day.
- **Raise the in-progress limit.** The lane is still held.
