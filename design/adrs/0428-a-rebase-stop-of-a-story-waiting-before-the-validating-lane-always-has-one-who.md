---
id: ADR-0428
title: "A rebase stop of a story waiting before the validating lane always has one who can settle it: a stalled merge goes to the story's agent, each later stop starts it again, and its close-out continues the rebase"
status: accepted
date: 2026-12-31
supersedes: []
superseded_by: []
refines: [ADR-0400, ADR-0401]
topics: [workflow, merge-queue, acceptance, flai]
---

# ADR-0428 A rebase stop of a story waiting before the validating lane always has one who can settle it: a stalled merge goes to the story's agent, each later stop starts it again, and its close-out continues the rebase

## Context

[ADR-0401](0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md) §3 keeps a story whose rebase stops on conflicts where it waits: the merger settles the stop, or, while the merger cannot run, the story's agent does. A send-back is only the fallback for when neither can. [I-0520](../issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md) names three cases the two ADRs leave open, and one beside them.

- **The merger stops being able to settle a merge it has.** [ADR-0400](0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md) §1 asks whether the merger can run once, at the stop. When `rebase-merge` is turned off afterwards, or the merger's run ends with a block it recorded nothing for, no one takes the merge up. The next rebase and resolve finds the rebase waiting and sends the story back.
- **The rebase stops a second time.** The agent continues the rebase, and a later commit stops. flai serve writes the stop on the same thread, and starts the agent once for the thread, not for the stop.
- **The agent runs in a container.** The main checkout's `.git` is read-only there ([ADR-0246](0246-a-container-that-runs-a-story-s-agent-mounts-the-main-checkout-s-git-read-only.md)), so `git add` of new content fails and `flai stream sync` refuses. A story in review has no open task whose `task_done` would sync on the host.
- **A sync of a story in progress is aborted under its agent.** ADR-0401 §4 checks that the worktree is clean before it syncs. An edit the agent makes between that check and the abort is undone by the abort.

## Decision

**A rebase stop of a story waiting before the validating lane always has one who can settle it, and the story stays where it waits. A merge the merger can no longer settle goes to the story's agent. flai serve starts the agent once for each stop. A close-out the agent asks for while its rebase waits continues the rebase on the host. A sync of a story in progress that flai serve aborts keeps the edits its agent made meanwhile.** This refines ADR-0400 §3, §4, and §6 and ADR-0401 §3 and §4.

### 1. A stalled merge

An open rebase merge of a story waiting before the lane has stalled when no merger run is live on it and either holds:

- The `rebase-merge` host action is off. The operator cannot settle a block then either, since the action gates that write too (ADR-0400 §7).
- A pending file waits on the merger alone, and the merger's agent cannot be started, or its run for this round has ended with no conversation awaiting it.

A pending file waits on the merger alone when it has a block with no recorded decision. So does one with no block left open for the operator: a file with no blocks, such as a binary one, and one edited since it was approved.

It has not stalled in these cases, where someone still has it:

- The round waits its turn for the project's one merger run.
- The budget state holds the merger's start.
- Every pending file waits on the operator, for a block left open on record, and the action is on.

A merge of a story in progress is not judged. Its agent's own sync says how to take the stop over from a merger that cannot run.

### 2. The hand-over to the agent

- flai serve's look asks a rebase and resolve of the story, as `flai`, for each stalled merge, once per round, and once more when the merger had the merge back in between. It does so while `rebase-merge` is off too, as it asks for the continuation of ADR-0401 §3.
- The job judges the merge again. When it has stalled, the job ends its record as `superseded`: the rebase still waits, so the record does not say it was aborted.
- Files already approved stay as they are on disk. The job puts each pending file back as git left it at the stop, with its conflict, or, when one side deleted it, the other side's file. What the merger wrote there is dropped.
- The rebase stays waiting, and the story's agent has it on the thread `Rebase stopped: S-nnnn`, as ADR-0401 §3 says for a merger that cannot run.
- When the agent cannot be started either, the job aborts the rebase, ends the merge as `aborted`, and sends the story back. It does the same when the record cannot be ended or a path cannot be put back, so that no stop is left with no owner. When git refuses the abort, the rebase still waits, so the merge ends as `superseded` and the send-back says that it waits.

### 3. A later stop starts the agent again

- A stop is an entry by `flai` on the story's `Rebase stopped` thread, save the two that tell of none: the note that resolved the thread, and why a send-back on the operator's reply was refused. flai serve starts the agent once for each, not once for the thread.
- It starts the agent for a later stop only while a rebase still waits in the worktree. A run live as the stop is written may settle it, and nothing is started beside that run.
- An entry that says a close-out did not continue the rebase (§4) counts as a stop once, until the next real one. An agent that keeps asking and never settles the stop is so started once more for it, and not without end.
- A close-out resolves the thread only when it ran after the newest stop.

### 4. A close-out continues the rebase

- A close-out asked for with the MCP tool `verify`, or `flai verify S-nnnn --job`, is taken as a rebase and resolve when the story waits before the lane, a rebase waits in its worktree, and its `Rebase stopped` thread is open. It holds for an agent on the host and in a container.
- The request is the agent's word that it settled the stop, whoever makes it. For it alone, the job stages on the host each unmerged path, and each other tracked file changed since the stop, which the sync refuses unstaged too, deleted ones included. It then syncs, which continues the rebase, and closes out.
- The request covers the stop it was made on. When the rebase waits on another by the time the job runs, as after a restart of flai serve, or the merger has it, the job stages nothing.
- When a path still has a conflict marker, or flai cannot read or stage it, the job stages nothing. It ends stopped at its rebase, the story stays where it waits, and the job's entry on the thread names each such path.
- When git still reads a staged path as unresolved, such as one with a line of seven equals signs, the rebase stays with the agent too, and the thread names the path.
- For an agent in a container, flai serve checks the worktree's git pointers before it runs git there ([ADR-0274](0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)). Pointers changed while the job runs stop it, and the story is sent back.
- A close-out that fails at a step after the rebase was continued sends the story back, as ADR-0313 §6 says of any rebase and resolve.
- A rebase and resolve that `flai` or the operator asks for stages nothing: neither says the agent is done.
- A later stop goes where any stop goes: to the merger while it can run, else to the agent, by §3.

### 5. A sync keeps the agent's edits

- Before flai serve aborts its sync of a story in progress, it takes the worktree's unstaged changes to tracked files outside the conflicting paths, as a diff. After the abort it applies the diff, so that an edit returns without main's lines.
- An edit that does not apply is kept as a patch under `.flai-cache/agents/S-nnnn/sync-edits/`, which the story's container mounts, and the file stays as the branch has it.
- When the diff can be neither taken nor kept, nothing is aborted: the rebase stays waiting. When git refuses the abort, the rebase stays waiting too, and the patches are kept as copies.
- The agent's notice names each file restored, each patch kept, and a rebase left waiting.
- Three edits are still lost with the abort: one to a path that is itself in conflict, which flai cannot tell from git's conflict text; one the agent has staged; and one made between the diff and the abort.

## Consequences

- A story in review is sent back for a conflict only when neither the merger nor its agent can take it, or its agent says so.
- Turning `rebase-merge` off hands every open merge of a waiting story to its agent. What the merger wrote in files not yet approved is dropped, and so are blocks it left open for the operator.
- An agent in a container settles a stop with file edits and one MCP call. It needs no git write.
- An agent that asks for its close-out before it settled the stop learns so from the thread, and nothing is staged. A file resolved wrongly with no marker left is staged, as the agent's own `git add` would, and the close-out judges it.
- An agent whose run ends without settling its stop, and without failing, is not started again until a new stop is written. The story then waits in review with its thread open, held from the lane.
- ADR-0401's consequence that the race with a working agent costs a skipped sync and not lost work now holds for the abort too, save for the edits §5 names.

## Alternatives considered

- **Start the merger again before the agent takes over.** A second run costs a session, and the first has already ended without settling the file.
- **An MCP tool that only syncs.** The agent would still need `git add`, which fails in a container.
- **Stage on every rebase and resolve.** One that `flai` asks for on a schedule would stage a file its agent is still resolving.
- **Record a stalled merge as `aborted`.** The rebase still waits, and the record would claim it was undone.
- **Restore the whole contents of an edited file after the abort.** The file held main's lines as the rebase had laid them down, and the branch at its old head would take them as the story's own.
