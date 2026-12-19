---
id: ADR-0397
title: "flai serve lands a story from the validating lane with flai accept --lane on its state job, judging main's move since the job by any overlap with the story's change, and refuses an approval while the lane's pull is held"
status: accepted
date: 2026-12-19
supersedes: []
superseded_by: []
refines: [ADR-0176, ADR-0301, ADR-0394]
topics: [workflow, merge-queue, acceptance, flai]
---

# ADR-0397 flai serve lands a story from the validating lane with flai accept --lane on its state job, judging main's move since the job by any overlap with the story's change, and refuses an approval while the lane's pull is held

## Context

[ADR-0394](0394-a-validating-lane-a-state-of-the-waiting-kind-after-review-with-a-wip-limit-of.md) decides a validating lane: a state of the `waiting` kind after review, with a WIP limit of 1 by default, the only state a story's acceptance leaves from. flai serve pulls an approved story into it, rebases and verifies it once over main in the state job, restarts the job when main brings in paths that overlap the story, and lands it on a pass. S-1012 builds the pass. Building it decided what ADR-0394 leaves open:

- **The landing's command.** ADR-0394 § Decision 2 lands a story "through `flai accept`, as its approver, as the merge queue's landing does" ([ADR-0176](0176-the-merge-queue-lands-each-story-of-a-passing-batch-through-flai-accept-batch.md)). The queue's landing is `flai accept --batch <id>`, whose gate reads a batch: its result, its order, its rebased heads, and the main it expects. The lane has no batch.
- **The held pull.** Choice 5 makes `flai queue hold` hold the lane's pull, "the operator's way to move a story into the lane by hand and accept it there". Choice 3 makes an acceptance of a story in review its approval. It does not say what an approval does while the pull is held, nor what `--without-queue-tiers` and `--without-kluster`, which land a story by hand, do for a story in review.
- **The orchestrator's approval.** Choice 4 holds it to [ADR-0093](0093-with-accept-reviews-on-the-orchestrator-accepts-a-story-in-review-through-flai.md)'s conditions. It does not say what `flai accept --by orchestrator` needs of a story in review once that acceptance approves instead of landing.
- **Main's move.** Choice 6 restarts a validation on a move of main outside flai's folders that overlaps the story's change set, "through the function the auto-resolve trigger shares with the gate" ([ADR-0395](0395-flai-serve-asks-on-its-own-for-a-story-s-rebase-and-resolve-only-when-main.md)). That function, `verify_behind_main`, blocks only when an overlapping path selects a tier the story's report ran. It does not say how a job that passed but cannot land is restarted.
- **The epic's move.** § Decision 1 outlines the epic's move from review into the lane with the rules `children-closed` and `criteria-ticked`. Choice 1 says an epic follows its stories into the lane ([ADR-0301](0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §2, [ADR-0076](0076-an-epic-follows-its-stories-to-ready-and-in-progress-with-the-first-to-review.md)). An epic follows its last open story into the lane while that story is still open, so `children-closed` refuses the epic's step, and a step the epic cannot take refuses the story's move.
- **A story with no approval.** The operator can move a story into the lane by hand. Choice 4 lands a story as its approver; a story moved in by hand may have none.
- **The journal.** § Decision 2 journals every event of the lane: entered, job started, restarted and why, landed, sent back and its cause. It does not name the entries.

## Decision

**flai serve lands a story from the validating lane with `flai accept <story> --by <approver> --lane <job>`, whose own gate takes the state job's verification and judges main's move since it by any overlap with the story's change; an approval is refused while the lane's pull is held; and every event of the lane is journalled under a `lane.*` method.** This refines ADR-0394, ADR-0176, and ADR-0301 for a project whose workflow has the lane. [workflow.md](../system/workflow.md#how-flai-serve-runs-the-lane) describes the pass, and [flai-cli.md](../system/flai-cli.md#the-validating-lane-pass) its functions.

### 1. `flai accept --lane <job>` is the lane's landing

flai serve lands a story whose state job for its entry into the lane passed with `flai accept <story> --by <approver> --lane <job>`, in the main checkout, as the merge queue lands a batch's story. The approver is who approved the story, as the merge queue's state records the approval. The landing takes the job's verification in place of the story head's own, and its verified commit is the head the job rebased and verified. Its gate refuses it, before anything is merged, unless all of these hold:

- the story is in the lane, read by its role;
- the job is the story's latest state job, ran for its entry into the state it is in, ended, and passed;
- the story's branch is at the head the job verified;
- main is where the job verified it, or moved since only by paths that restart nothing (§4).

It is gated on neither `queue_tiers`, `verify_behind_main`, nor `verify_suites`, since the job verified the story over the main it lands on. It still waits for the kluster gate. It is refused beside `--batch`, `--verified`, `--without-queue-tiers`, and `--without-kluster`, and under `FLAI_ROLE=orchestrate`. With `--by orchestrator` it needs no `--verified` and no `--evidence`, and writes the job under `### Accepted by the orchestrator`. A story only the operator accepts lands only as the operator. The landing records the approval landed in the merge queue's state.

Why: `--batch`'s gate reads a batch the lane never builds, and a second meaning for one flag would make each refusal ambiguous. A flag of its own keeps one acceptance flow, as ADR-0176 chose, and names in the story's history which verification it landed on.

### 2. An approval is refused while the lane's pull is held

While `flai queue hold` holds the lane's pull, an acceptance of a story in review is refused, whoever accepts, by `flai accept`, `flai move <story> done`, the board, or the orchestrator. The refusal names the landing by hand: hold the pull, move the story into the lane with `flai move`, and accept it there. `--without-queue-tiers` and `--without-kluster` are refused for a story in review, held or not, with the same way out. `flai queue add` still approves while the pull is held, and the lane pulls in approval order once it resumes.

Why: an acceptance the lane will not pull would read as done when nothing happens, and the hold is how the operator takes the landing into their own hands. A landing by hand from review would skip the lane's verification over main, which is the lane's purpose, and the overrides exist for a landing by hand, which the lane alone gives.

### 3. The orchestrator's approval needs `--verified` and `--evidence`

The orchestrator's acceptance of a story in review is its approval, and it is refused without `--verified`, the head its verifier passed, and `--evidence`. The approval is held by the orchestrator's acceptance's conditions, as `flai queue add --by orchestrator` is (ADR-0093). So a story only the operator accepts, such as one whose branch changes the workflow file, is refused to it. The merge queue lists such a story eligible under the lane, so the lane lands it on the operator's approval (ADR-0394 choice 4).

Why: the approval is the last act of judgement before the story lands. The lane's landing takes the job's verification for the verifier's, as the queue's does, so what the orchestrator vouches for has to be checked when it approves, not after.

### 4. Main's move counts by any overlap, and a passed job that cannot land restarts once per head of main

The state job records `Base`, the commit of main its rebase ran over. At each step's end, and at each poll of a cluster step's wait, while main's head moved since the last judgement, it judges main's move since `Base` with the gate's own reading, `verify.BehindMainSince`: the same paths, the same leave-outs of flai's folders the branch does not change ([ADR-0342](0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md) §4), and the same overlap ([ADR-0303](0303-an-acceptance-s-verify-behind-main-sends-back-only-the-tiers-selected-by-the.md)). `Base` does not move with each look. Any path that overlaps the story's change set restarts the job, whether it selects a tier or not. So does a move the judgement cannot read, or one with no passing `flai verify` of the story to give its change set. The landing's gate judges main the same way, from the head the job verified.

A restart ends the job `stopped`, outcome `main moved`, sends nothing back, opens no thread, and keeps the approval. The next look starts a new state job for the same entry at main's new head. A job that passed but whose landing main's move refuses is restarted the same way. Each entry is restarted once per head of main: a move to a head it was restarted at already restarts nothing and is logged.

Why: the job lands what it verified, with no close-out after it. An overlapping path that selects no tier, such as a Go file that imports the story's package under a tier the job did not run, can still break the story where nothing would test it again before main. The rule's leave-outs keep the restarts to moves that can reach the story, which choice 6 asks. Once per head keeps a rebase that cannot reach main's head from restarting forever.

### 5. The epic's move into the lane carries no `children-closed`

A workflow file with the lane gives the epic's move from review into the lane `criteria-ticked` and not `children-closed`. The epic's acceptance, out of the lane, keeps `children-closed`. `flai/internal/workflow/testdata/validating-board.md` shows it. This corrects ADR-0394 § Decision 1's outline.

Why: choice 1 has the epic follow its stories into the lane, and the epic follows its last open story in while that story is still open. `children-closed` would refuse that step, and with it the story's move. The acceptance still needs every child closed.

### 6. A story in the lane with no approval is the operator's to accept

flai serve lands no story in the lane that has no approval in the merge queue's state, such as one the operator moved in by hand. Its state job runs, and the operator accepts it with `flai accept`.

Why: the landing records its approver as who accepted (ADR-0394 choice 4), and with no approval there is nobody to record. A move into the lane by hand is the operator's way to land a story themselves.

### 7. The `lane.*` journal entries

flai serve journals each event of the lane in the host's journal, action `close-out`, outcome `done`, as the state job's own entries are:

| Method | By | Detail |
|--------|----|--------|
| `lane.entered` | the approver | `<story> entered <lane> from <review>, approved by <by> at <at>; the lane holds <n> of its limit of <limit>, room for <m> more` |
| `lane.hold` | `flai serve` | `validating lane held by its preflight, so it pulls no story until the main checkout is clean: <files>; thread <id>`, and on clearing `validating lane preflight hold cleared: main is clean after <duration> held since <at>, so the lane pulls approved stories again` |
| `lane.landed` | the approver | `<story> job <job> landed from <lane> at <commit>, approved by <by> at <at>` |
| `lane.returned` | `flai serve` | `<story> job <job> returned from <lane> to <review>, <approval>: <refusal>` |
| `lane.sent_back` | `flai serve` | `<story> job <job> cause=<cause> step=<step>: sent back from <lane> to <state>[ on <thread>], <approval>; log <log>` |
| `lane.restarted` | `flai serve` | `<story> job <job> step=<step>: restarted in <lane>, approval kept: <main> moved from <a> to <b> by paths that overlap <story>'s change: <paths>` |

`<approval>` is `approval by <by> withdrawn`, or `no approval to withdraw`. `cause` is `conflict` for a rebase that stopped, `suite` for a suite that failed, and `kluster` for a deploy or checks that failed: the causes of S-1009's rework section ([ADR-0396](0396-flai-stats-reports-per-week-under-rework-the-revalidations-of-each-story.md)). `step` is `rebase`, `suite:<name>`, or `kluster:<step>`. No `lane.*` entry is a validation: the state job's own `state.job` entry is, the restarted job's included.

Why: the rework figures need the cause of each send-back and the reason for each restart, and the story first in each detail is how the journal's readers find a story's entries. A method per event lets a reader count one kind without parsing every detail.

## Consequences

- The lane lands through the same acceptance flow as every other landing, so its transitions, acceptance commit, archive, and figures read as an acceptance by hand.
- The operator cannot land a story from review while the lane is in the workflow. Landing by hand takes a hold and a move into the lane.
- A story's job restarts on more of main's moves than `verify_behind_main` would send back, but only on paths that overlap its change set.
- A job restarted at a head of main it cannot rebase to stays in the lane, approval kept, until main moves again or the operator acts.
- Whoever writes a workflow file with the lane gives the epic's move into it no `children-closed`.
- A story moved into the lane by hand waits there for the operator after its job passes.
- The journal holds the lane's history, so a reader can follow each story's entry, restarts, and landing or send-back.

## Alternatives considered

- **Reuse `--batch` with the job's ID.** Lost: its gate reads a batch's order and heads, which the lane has none of, and one flag with two gates would make every refusal ambiguous.
- **Accept the approval while the pull is held, and pull it once resumed.** Lost: the hold is the operator taking the landing into their own hands, and an approval that waits silently would read as an acceptance that did nothing.
- **Let the override flags land a story from review.** Lost: it would land a story the lane never verified over main.
- **Judge main's move by the tiers it sends back, as `verify_behind_main` does.** Lost: no close-out follows the lane's landing, so an overlap that selects no tier would reach main untested.
- **Restart a passed job at every look while main's move refuses its landing.** Lost: a rebase that cannot reach main's head would loop.
- **Keep `children-closed` on the epic's move and move the epic after its last story lands.** Lost: the epic would then never follow its stories into the lane, as choice 1 says it does.
- **Land a story in the lane with no approval as `flai serve`.** Lost: the landing would record no person or role as who accepted.
