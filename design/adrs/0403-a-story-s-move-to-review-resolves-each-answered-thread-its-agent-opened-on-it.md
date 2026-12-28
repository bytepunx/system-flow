---
id: ADR-0403
title: "A story's move to review resolves each answered thread its agent opened on it, all or none with the move, and task_done and inbox list them until then"
status: accepted
date: 2026-12-28
supersedes: []
superseded_by: []
refines: [ADR-0109, ADR-0365, ADR-0377]
topics: [threads, workflow, acceptance, cli]
---

# ADR-0403 A story's move to review resolves each answered thread its agent opened on it, all or none with the move, and task_done and inbox list them until then

## Context

An open thread holds a story's acceptance, whatever it asks ([D-0756](../digest/D-0756-an-open-thread-holds-a-story-s-acceptance-whatever-it-asks-flai-exempts-no-kind.md)). flai already resolves the threads on a finished item: [ADR-0109](0109-archiving-an-item-resolves-the-threads-still-open-on-it.md) at an archive, [ADR-0365](0365-no-thread-stays-open-on-a-finished-item-and-none-opens-on-one.md) at a cancellation, and [ADR-0377](0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md) for every thread left on one. Nothing resolves a thread on an item still being worked, once its question has an answer and the answer is carried out.

S-1058 and TH-1620 show the cost:

- S-1058's agent asked on TH-1620 where each new row of an inventory lands.
- The orchestrator answered with a recommendation.
- The operator confirmed it at 2026-12-24T16:22:45Z, which started the agent again.
- The agent carried out the answer and moved S-1058 to review at 16:25:45Z. It did not resolve the thread.
- The operator resolved TH-1620 by hand at 16:26:54Z, before the acceptance could go on.

The status of a thread does not say it is answered. `ReplyWith` marks a thread `answered` on any entry not the opener's, flai's own notices included. So a selection has to read the thread's newest entry.

The operator asked for this on 2026-12-24: close answered threads that wait for no response, by nudging the story's agent, and by resolving them once the answer is carried out.

## Decision

A thread the story's agent opened, whose question has an answer, is resolved by the agent once the answer is carried out, and by flai at the story's move to review when the agent did not.

1. **Answered and not resolved.** A thread is answered and not resolved when all of these hold:
   - It is not resolved.
   - It is on the story, on a task of it, or on its narrative ([ADR-0377](0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md) §2).
   - The story's agent opened it: `agent-S-nnnn`, or the `by` of the story's newest move to `in-progress`.
   - Its newest entry, passing over flai's own notices, is someone else's answer, or a confirmation of a recommendation, the operator's or flai serve's by timeout.

   Left open: a thread whose newest entry is the agent's, since it asked again after the answer; one with a recommendation still pending; one that awaits the operator or another agent; and one a planner or the orchestrator opened.
2. **The nudge.** `task_done`, `flai task done`, and `inbox` list each such thread, with a line that says to resolve it once the answer is carried out.
3. **The resolve at the move to review.** `flai move` and the MCP tool `item_move`, on a story's move to `review`, resolve each such thread. They do it after the move's rules pass and before the first save, through a callback in `workitem.MoveChecks` and `MoveOptions`, since `workitem` cannot import `threads`. The entry is `Resolved: answered by <author> at <time> and carried out; resolved at S-nnnn's move to review`, by the mover. It is all or none with the move:
   - When a resolve fails, the threads already resolved are written back, the move is refused naming the thread, and nothing moves.
   - When a later save of the move fails, the resolves are undone.
   - `--json` and `item_move` name the threads in `resolved_threads`.
   - flai serve's own moves, through `TransitionAll`, pass no checks and resolve nothing.
4. **The conventions.** They tell the story's agent, and the orchestrator for its own threads, to resolve each thread once its answer is carried out, with a reason that names the answer and what it did.

## Consequences

- No answered thread of the story's agent holds its acceptance.
- The operator no longer resolves an answered thread by hand to accept a story.
- A thread the agent still needs stays open, because the agent writes on it, and its entry is then the newest.
- A planner's threads are untouched: the move resolves only threads the story's agent opened.
- The narrative's mirrored `## Open questions` drops each thread the move resolves.

## Alternatives considered

- **Resolve at `task_done`.** Too early: the task that closes may not be the one that carries out the answer.
- **Resolve at the acceptance.** The operator would still see the thread open on the review page, which is what this removes.
- **Refuse the move to review while one is open.** The agent would resolve it by hand and move again: two steps for the same outcome, as ADR-0109 argued for an archive.
- **Resolve by status alone.** flai's own notices set `answered`, so a thread with no answer would be resolved.
