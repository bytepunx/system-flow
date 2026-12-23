---
id: ADR-0401
title: "When main's head moves, flai serve rebases each story waiting before the validating lane, and syncs each story in progress, whose branch main's new paths overlap; a conflicted rebase stays with the story where it waits, settled by the merger or else by the story's agent on a thread of its own, and the lane sends a story back to in-progress only when neither can settle it"
status: accepted
date: 2026-12-23
supersedes: []
superseded_by: []
refines: [ADR-0313, ADR-0394, ADR-0395, ADR-0400]
topics: [workflow, merge-queue, acceptance, flai]
---

# ADR-0401 When main's head moves, flai serve rebases each story waiting before the validating lane, and syncs each story in progress, whose branch main's new paths overlap; a conflicted rebase stays with the story where it waits, settled by the merger or else by the story's agent on a thread of its own, and the lane sends a story back to in-progress only when neither can settle it

## Context

[ADR-0394](0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md) choice 8(a) settled that stories waiting in review are never rebased or re-verified before their turn: the lane verifies each story over main once, at its turn. It saved re-verifies, and it made the lane's entry rebase the first rebase a story in review meets.

Authstar took up the validating lane on 2026-12-22. Its E-0008 client stories each added a language at the same places in `ci.yml`, `scripts/test.sh`, `system-flow.yaml`, and two documents. flai reported the overlap ahead of time: `wip.overlap` at S-0135's close-out, then "story/S-0135 conflicts with story/S-0136 (in review)" in S-0135's own lane job. When S-0135 landed at 11:16:26, S-0136 entered the lane in the same second. Its rebase stopped on five paths, flai aborted it, and S-0136 went back to in-progress (authstar TH-0294). S-0134 had met the same over S-0133 an hour before (TH-0293), and S-0145 met it over S-0114 later (TH-0298). Each conflict was additive: keep both sides' lines. Authstar records it as its I-0125, at count 3. Its operator, after reading 36 rebase send-back threads since 2026-11-15: "this should have been happening all along, we should not push something we can detect and address down to the operator." At a lane limit of 1, N stories that touch the same lines cost up to N−1 send-backs, each with a fresh close-out and cluster deploy.

What flai does today, read from the code:

- **The look.** `lookBehind` (`flai/internal/serve/autoresolve.go`) looks every 30 seconds for stories behind main. Its candidates are the stories `flow.AwaitsAcceptance` gives, which with the lane is only the lane's state. It skips a story the merge queue has enqueued (`queue.EnqueuedAs`), and with the lane an approval is that enqueue, so an approved story is skipped too. A story in review is never looked at. `behindMain` judges a candidate with `verify.BehindMainWhen`, the gate's own function ([ADR-0395](0395-flai-serve-asks-on-its-own-for-a-story-s-rebase-and-resolve-only-when-main.md), S-1010).
- **The rebase and resolve job** (`flai/internal/serve/resolvejob.go`). `rebase` runs `flai stream sync` in the story's worktree. On conflicts, `handToMerger` records the stop as the story's rebase merge while the merger can run ([ADR-0400](0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md) §5), and otherwise the rebase is aborted. Either way `settle` sends the story back to in-progress with a thread. `resolveRefusal` refuses a story not in a state the acceptance leaves from, so neither the operator nor the orchestrator can ask it for a story in review.
- **The lane's state job** (`flai/internal/serve/statejob.go`). `runRebase` hands a conflict to the merger in the same way, and `settle` sends the story back along the lane's `send-back` transition. `flai accept --lane` at the landing (`flai/internal/serve/lane_land.go`) does the same.
- **The hold.** `mergequeue.ComputeWith` (`flai/internal/mergequeue/eligible.go`) gives the reasons a story waiting for the lane is not eligible. None of them says a rebase is unfinished in the story's worktree or that its conflicts are not yet settled.
- **The agent.** Every start of a story's agent on a send-back gates on `isActive` (`flai/internal/serve/kinds.go`), so none starts the agent of a story in review.
- **The notice.** An acceptance records an `overlapped` notice for each open story whose claim its change reaches (`overlapsOf` in `flai/cmd/accept_overlap.go`, `RecordOverlap` in `flai/internal/itemedit/notice.go`). The agent of a story in review is told to do nothing with it (ADR-0394 choice 8). No flai serve code syncs a story in progress.

S-1010 has since narrowed what makes a story behind main to what the acceptance itself would stop on. So rebasing a story in review over the landings that overlap it no longer costs what ADR-0394 avoided in choice 8.

## Decision

**When main's head moves, flai serve rebases each story waiting before the validating lane, and syncs each story in progress, whose branch main's new paths overlap, judged by the acceptance gate's own function. A rebase that settles cleanly leaves the story where it is. A conflicted rebase stays with the story where it waits: the merger settles it, or, while the merger cannot run, the story's agent on a thread of the story's own, and the lane holds the story until the conflict is settled and a close-out has passed. The lane sends a story back to in-progress only when neither can settle it.** This supersedes ADR-0394 choice 8(a), amends ADR-0400 §4 and §5 for a story waiting before the lane, and refines [ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md) §6 and ADR-0395.

### 1. What a landing asks

- A landing is any move of main's head: a story landed through the lane, `flai accept`, or the merge queue, or any other commit.
- flai serve's 30-second look asks for a rebase and resolve of each story waiting before the lane whose branch main's new paths overlap. Those are the stories in a state `Workflow.ApproveIn` gives (review, with the lane or the baseline), and in a state the acceptance leaves from that is not a validating lane.
- Overlap is judged by `verify.BehindMainWhen`, the function `lookBehind` and the acceptance gate share ([ADR-0303](0303-an-acceptance-s-verify-behind-main-sends-back-only-the-tiers-selected-by-the.md), ADR-0395 §1). It asks when main brought in a path the story's branch changes, so its rebase could stop, or when the gate would send back a tier its verify ran, or cannot tell. A story with no passing verify keeps ADR-0395 §3's rule.
- It asks once per story per head of main, as today.
- With the lane, an approval no longer skips a story. The enqueue skip stays for a project without the lane whose merge queue batches and is not held (ADR-0395 §2).
- Stories in the lane are left to the lane's state job and its restart rule (ADR-0394 choice 6). The look does not ask for them.
- The other skips of ADR-0395 §5 stand: a job running, a request waiting or held, a thread on the story or a task ([ADR-0376](0376-flai-serve-asks-for-no-rebase-and-resolve-of-its-own-for-a-story-in-review-that.md)), no worktree, a rebase waiting (but §3's continuation), and an upgrade's drain.
- The rebase and resolve job runs for a story in any state of this section, whoever asked. `flai accept --resolve`, the host method `accept.resolve`, and the MCP tool `resolve` no longer refuse a story in review.

### 2. A clean rebase

- The story stays in its state and keeps its place in the lane's order: its approval, who gave it, and when, are kept.
- The job's close-out runs at the rebased head, as ADR-0313 §4 runs it, so that a passing verify stands at the head the lane and the acceptance read. It runs again only the tiers that main's paths overlapping the story's change set send back, as `verify.BehindMainWhen` judges them ([ADR-0338](0338-flai-serve-asks-for-rebase-and-resolve-on-its-own-for-each-story-in-review.md) §3, [ADR-0342](0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md) §5). Every other tier of its last verify is reused across the clean rebase. With none sent back, only the close-out's steps that always run do, and the last verify carries over.
- No thread is opened, no agent is started, and nothing is asked of the operator.
- A close-out that fails after a clean rebase still sends the story back, as ADR-0313 §6 says.

### 3. A conflicted rebase of a story waiting before the lane

- **While the merger can run** (ADR-0400 §1): the job records the rebase merge and leaves the rebase waiting, as ADR-0400 §5 records it. The story stays where it waits. The job's outcome is `stayed in review`, not `sent back`; it opens no thread and starts no agent. Its journal entry and its reason name the merge.
- **The continuation.** Once every file of the round is approved (ADR-0400 §4), the look asks a rebase and resolve of the story, as `flai`, with the rebase waiting in its worktree, and even while a thread holds the story (ADR-0376), since the job finishes a rebase already begun. The job's `flai stream sync` continues the rebase, as [ADR-0294](0294-flai-stream-sync-continues-a-rebase-whose-stop-the-agent-resolved-and-staged.md) continues a resolved stop, and its close-out runs over the result. A later stop that `resolvable` cannot settle opens the next round, and the story still waits. A close-out that fails sends the story back, as ADR-0313 §6 says.
- **While the merger cannot run** (ADR-0400 §6): the job leaves the rebase waiting and starts the story's agent on a thread of the story's own, titled `Rebase stopped: S-nnnn`, naming the paths, the commit of main, and the job's log. The story stays where it waits. The agent resolves each path, `git add`s it, runs `flai stream sync`, which continues the rebase (ADR-0294), asks for the close-out with `flai verify S-nnnn --job` or the MCP tool `verify`, and ends. It never moves the story to in-progress for the conflict alone. flai serve resolves the thread once no rebase waits in the worktree and a close-out has passed at the branch's head.
- **The hold.** A story is not eligible for the lane while a rebase is unfinished in its worktree, a rebase and resolve of it is asked for or running, or no close-out has passed at its head since a conflicted rebase. `mergequeue.ComputeWith` gives it a reason of the new kind `rebase_unsettled`, naming which of the three holds, and the lane's pull passes over it with its place kept (ADR-0394 choice 9).
- **The operator.** Nothing is put to the operator for a conflict alone. Only the blocks the merger leaves open wait for them, as ADR-0400 §4 says.

### 4. Stories in progress

- At each head of main, flai serve syncs each story in progress that main's new paths overlap, by `verify.BehindMainWhen` as in §1. For a story with no passing verify, as most in progress are, it syncs when main brought in a path its branch changes, and not, as ADR-0395 §3 would, for every path outside flai's folders.
- It syncs only when the story's worktree has no uncommitted changes, no job runs in it, and no rebase waits there. It runs this flai's `flai stream sync S-nnnn` in the worktree, as `flai`, once per story per head of main.
- A sync that stops on conflicts is aborted, so a rebase never waits under a working agent. The agent's next `task_done` or `flai stream sync` meets the same stop, and there it goes to the merger as ADR-0400 §5 says, or to the agent itself.
- A story not synced, for a dirty worktree, a job, or a rebase waiting, is synced at its agent's next `task_done` or `flai stream sync`, as today.
- Its agent is told by a notice in its inbox, beside the `overlapped` change: what landed, and what the sync did: synced cleanly onto which commit, stopped on which paths and aborted, or not run and why.

### 5. The lane's entry rebase and its landing

- In the normal case a story enters the lane already rebased onto main by §2 or §3, and the state job's rebase step finds nothing to replay.
- When main moved again since, the lane's restart rule applies (ADR-0394 choice 6).
- When the lane's rebase stops on conflicts, in the state job's rebase step or in `flai accept --lane` at the landing, the story goes back to review with its approval kept, along the lane's move from the lane to review, which has no send-back effect. The lane frees at once. The conflict is then handled as §3 says: the merger has it, or the story's agent does, and §3's hold keeps the story out of the lane until it is settled.
- The lane sends the story back to in-progress, along its `send-back` transition with a thread, only as the fallback: when the merger cannot run and the story's agent cannot be started, because its agent is disabled or the harness refused it. The story's agent, started on the conflict, may also find it cannot settle it and send the story back itself, with a reason.
- A suite, a cluster step, or a landing refused for the story's own reason goes where ADR-0394 choice 7 says, unchanged.

### 6. What this replaces and amends

- It supersedes ADR-0394 choice 8(a), "never rebased or re-verified before their turn", with §1 to §3. Choice 8's refusal of `flai accept --resolve` and the MCP `resolve` for a story in review goes with it (§1).
- It replaces choice 8's last paragraph on the `overlapped` notice. The agent of a story in review still does nothing with the notice and runs no `flai stream sync`: flai serve rebases the story, and starts its agent on a thread only when §3 or §5 needs it. `work-management.md`'s rule on the notice says so.
- It amends ADR-0400 §5's rebase-and-resolve row and its lane row, for a story waiting before the lane, as §3 and §5 say: the merge is recorded and the story is not sent back. ADR-0400 §4's last point, that the story stays in in-progress or returns to it, holds only for a story in progress: a story waiting before the lane stays there, and flai serve closes it out (§3).
- It refines ADR-0313 §6: a conflict no longer sends back a story waiting before the lane. ADR-0313's send-back on a close-out that stops or fails stands.
- ADR-0400's `flai accept` row, for an acceptance without the lane, and the merge queue's handling of a batch's stop are unchanged.
- Everything else in ADR-0394, ADR-0395, ADR-0313, and ADR-0400 stands.

## Consequences

- N stories that touch the same lines cost no send-back for a conflict the merger settles, such as authstar's additive ones. Each is rebased while it waits, and enters the lane current.
- A story waiting in review may be re-verified when main overlaps it. That is the price ADR-0394 avoided in choice 8. S-1010's narrowed trigger keeps it to the landings whose paths the story's branch changes or whose overlap sends back a tier, and the tiers main's paths do not select are reused.
- The lane's entry job usually finds nothing to rebase, so its time goes to the suites and the cluster.
- A story with a conflict waits in review rather than in progress, and the board shows it there with its hold. Review's limit still counts it, so a story whose conflict waits on the operator's open blocks slows the pull.
- flai serve syncs an in-progress worktree that was clean at its check. An agent that writes a file between the check and the sync races it. The sync itself refuses a dirty worktree, so the race costs a skipped sync, not lost work.
- The fallback start puts a story's agent to work while its story is in review. The agent works on its branch without moving the story, and `work-management.md` says what it does there.
- Each look reads main's paths and the verify record for more stories: those in review as well as those in progress. That is a few git calls per story every 30 seconds, as ADR-0395 counted for review.

## Alternatives considered

- **Keep choice 8(a) and only send back earlier.** Sending a story back as soon as a landing overlaps it saves the lane's wasted entry, but it still costs a send-back and an agent's session for each conflict the merger could settle, which is what authstar's operator asked flai to stop.
- **Rebase every story on every move of main**, as ADR-0338 first had it. It brings back the re-verifies over digest entries and code a story does not touch that ADR-0395 and ADR-0394 removed.
- **Wait in the lane on the merge**, ADR-0394 choice 7(b). At limit 1 a story waiting in the lane holds every approved story behind it, for as long as the merger or the operator takes. Back in review, the story waits without holding the lane.
- **Send an in-progress story's conflicts to the merger from flai serve's own sync.** It would leave a rebase waiting under a working agent, whose next edit or commit would land in the middle of it. Aborting and letting the agent's own next sync meet the stop keeps one owner of the worktree at a time.
