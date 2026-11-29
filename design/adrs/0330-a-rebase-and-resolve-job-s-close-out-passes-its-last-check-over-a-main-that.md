---
id: ADR-0330
title: "A rebase and resolve job's close-out passes its last check over a main that moved while the acceptance's verify_behind_main would raise no blocker at the head it verified, and the job's record names each round and why it started"
status: accepted
date: 2026-11-29
supersedes: []
superseded_by: []
refines: [ADR-0156, ADR-0313]
---

# ADR-0330 A rebase and resolve job's close-out passes its last check over a main that moved while the acceptance's verify_behind_main would raise no blocker at the head it verified, and the job's record names each round and why it started

## Context

A rebase and resolve job ([ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md)) rebases a review story's branch onto main and runs its close-out at the rebased head. The close-out's last check, `flai verify <story> --sync-only`, fails whenever main gained a commit outside `wip/` while the tiers ran, and the close-out then syncs and verifies again, at most three rounds ([ADR-0156](0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md)). ADR-0156 §3 passes over none of main's commits, so each round runs again every tier main's new paths select.

[I-0398](../issues/I-0398-a-rebase-and-resolve-job-runs-the-whole-close-out-again-each-time-main-moves.md) records the cost. Job S-0817-20261117T042837Z ran three rounds and 33 minutes: the acceptances of S-0742 and S-0753 each brought in 36 or 37 paths that selected every tier, so each round ran integration again, 10 to 11 minutes. Had main moved a third time, the job would have ended at its round limit with nothing to show. With several stories in review, each acceptance restarts every other story's resolve job.

A story in review is not merged by its close-out. It is merged by an acceptance, and every acceptance but the merge queue's landing already judges what main brought in since the story's last passing verify: `verify_behind_main` ([ADR-0291](0291-every-acceptance-but-the-merge-queue-s-landing-waits-for-a-flai-verify-over.md)) sends back only the tiers selected by the main paths that overlap the story's change set ([ADR-0303](0303-an-acceptance-s-verify-behind-main-sends-back-only-the-tiers-selected-by-the.md)), of the suites the acceptance needs ([ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §3). A resolve job that runs a round the gate would not ask for repeats a judgement the acceptance makes anyway.

The round a job is on is only text in its log today, so the review page cannot say which round runs or why another started.

The operator confirmed this option on TH-1287, through `orchestration.permissions.confirm_after`.

## Decision

A rebase and resolve job's close-out passes its last check over a main that moved while the acceptance's `verify_behind_main` would raise no blocker at the head it verified, and the job's record names each round and why it started.

1. **The condition.** With the flag `--as-acceptance`, `flai verify <story> --sync-only` judges a branch whose sync step finds it lacking commits of main outside `wip/` by the acceptance's own gate, against the story's last passing report: the paths main brought in since that report's merge base, the ones that overlap its change set by ADR-0303's rule, and the tiers of the acceptance's suites those send back. When none is sent back, the sync step passes, with a note saying main moved, by how many paths, and that none sends back a tier the last verify ran; the last line is a pass. When a tier is sent back, the sync step stops, naming the tiers and the first overlapping paths. A report or a main that cannot be read stops it too, so the check never opens unread. The rebase step, and a stop at sync for anything else, behave as without the flag. Without the flag `--sync-only` is unchanged.
2. **One rule.** The judgement moves from `flai/internal/preview` into `flai/internal/verify`, so that the acceptance's `verify_behind_main` and the last check share one implementation. The blocker's words and behaviour do not change.
3. **Who asks for it.** Only a rebase and resolve job. flai serve sets `CLOSE_OUT_RESOLVE=1` in the environment of a job of kind `resolve`, and drops the variable from the host's environment for every other job, as it drops `CLOSE_OUT_FRESH`. `scripts/close-out.sh`, the repository's and the template's, read it, unset it before the tiers run, and pass `--as-acceptance` to every round's last check. The container close-out ([ADR-0274](0274-the-close-out-of-a-story-whose-agent-runs-in-a-container-runs-its-verify-in.md)) passes it from flai's own loop for a resolve job. A close-out job, and so the agent's close-out before review, keeps ADR-0156's rule: a story moving to review contains main.
4. **When it ends.** A resolve job whose last check passes over a moved main ends in that round, passing, and the story stays in review (ADR-0313 §6). What main brings in after is judged at the acceptance, as it is for every story in review. Another round runs only when the gate would block.
5. **The round line.** The scripts and the container close-out print, as each round after the first starts, `close-out: <why>; flai stream sync <story> (round N of M)`. The why is `the branch is behind main` or `main moved during the run`, and, when the last check named the tiers main sends back, `main moved during the run and sends back <tiers> for <paths>`. A pass over a moved main ends with the last line `close-out: <story> passed every step<in>; ready to move to review`, after verify's own line saying main moved and sends nothing back.
6. **The record.** `closeout.Status` reads the round lines of the job's log into `round`, the round the job is on or ended on, `rounds`, the most it may run, and `round_reasons`, one `{round, why}` for each round after the first. A sync for either why is the step `sync`. `resolve.status` answers them for a close-out job and a resolve job alike, and the review page shows the round while a job runs and, once it ended, the round it ended on with each later round's why. A job of one round says nothing of rounds.

This refines ADR-0313, whose resolve job's close-out now passes over a moved main the acceptance would let through and whose record names its rounds, and ADR-0156 §3, which a resolve job no longer applies to main's commits the acceptance's gate passes over.

## Consequences

- In I-0398's case the job ends in round 1 unless S-0742's or S-0753's paths overlap S-0817's change set. When they do, the next round runs again only what the patch-id reuse sends back, as before.
- A resolve job's passing verdict holds for the head it verified, not for main's head. The acceptance rebases the branch and lands it on that verdict only while `verify_behind_main` stays clear; otherwise it is refused, naming the tiers, and the operator asks for the close-out or rebase and resolve again.
- What ADR-0303 does not catch, a change carried through a chain of packages or a symbol shared without an import, can now reach main from a resolve job's story as it could from any story in review. The merge queue's batch, the next close-outs over main, and CI find it there.
- A suite the acceptance does not need never costs a resolve job a round (ADR-0312 §3).
- The template's `scripts/close-out.sh` passes `--as-acceptance` only under `CLOSE_OUT_RESOLVE=1`, which only a flai serve that knows the flag sets, so an older flai never sees the flag. Its changelog names the flai version.

## Alternatives considered

- **Apply ADR-0303's overlap rule to every round's reuse.** `sentBack` would select the tiers to run again by the overlapping paths in place of every path main brought in. It changes what every close-out reuses, the agent's before review included, against ADR-0156 §3, and it saves less: a round still runs, and a round whose paths overlap `flai/**` still runs integration.
- **One order for acceptances and resolve jobs.** flai serve would hold an acceptance while a resolve job runs. ADR-0156 rejected holding acceptances: it delays the operator's acceptances for minutes and couples every acceptance to every job.
- **Pass any moved main in a resolve job, with no gate.** The acceptance would still judge it, but the job would report a pass the acceptance then refuses, sending the operator back to the job.
- **Name the round only in the log.** The review page would still show a job running for half an hour with no word on why.
