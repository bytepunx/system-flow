---
id: ADR-0338
title: "flai serve asks for rebase and resolve on its own for each story in review behind main, a resolve job's close-out judges main's new paths by the acceptance's overlap rule, and the board card shows the job's step"
status: accepted
date: 2026-12-03
supersedes: []
superseded_by: []
refines: [ADR-0313, ADR-0330]
---

# ADR-0338 flai serve asks for rebase and resolve on its own for each story in review behind main, a resolve job's close-out judges main's new paths by the acceptance's overlap rule, and the board card shows the job's step

## Context

A rebase and resolve job ([ADR-0313](0313-rebase-and-resolve-runs-as-a-flai-serve-job-that-rebases-a-review-story-s.md)) rebases a review story's branch onto main and closes it out, and sends the story back to its agent only on conflicts or a failed step. It starts only when someone asks: the operator with the dashboard's Rebase and resolve button or `flai accept --resolve`, or the orchestrator under `orchestration.permissions.accept_reviews` ([ADR-0331](0331-under-accept-reviews-the-orchestrator-asks-flai-serve-for-rebase-and-resolve-of.md)). Every acceptance leaves the other stories in review behind main, and each waits for one of them.

The operator asked for rebase in review to be automatic: an agent only when the rebase stops on conflicts or a step fails, no test tier run again when the rebase changed none of the story's code, and the job's status on the board card.

A resolve job's close-out reruns, in its first round, every tier the paths main brought in select ([ADR-0156](0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md) §3). [ADR-0330](0330-a-rebase-and-resolve-job-s-close-out-passes-its-last-check-over-a-main-that.md) applied the acceptance's overlap rule ([ADR-0303](0303-an-acceptance-s-verify-behind-main-sends-back-only-the-tiers-selected-by-the.md)) to the last check only. The card showed nothing of a job: only the review page followed it.

## Decision

flai serve asks for rebase and resolve on its own for each story in review behind main, a resolve job's close-out judges main's new paths by the acceptance's overlap rule, and the board card shows the job's step.

1. **The request.** Every 30 seconds flai serve's verify pass looks at each story in review whose branch lacks commits of main that change paths outside `wip/`, or `wip/` paths the branch changes too (the sync step's rule, [ADR-0135](0135-the-sync-step-of-flai-verify-and-the-close-out-s-last-check-pass-over-commits.md)), and writes a resolve request by `flai`, once per story per main head; it forgets the head when the story leaves review. It skips a story with a job running or a request waiting or held, one the merge queue holds (enqueued or in a batch), one with no worktree or a rebase waiting in it, and every story while an upgrade holds new jobs. It journals the request under method `resolve.job` with outcome `asked` and the reason. The job is ADR-0313's, unchanged: a conflict or a failed step sends the story back through [ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)'s thread and flai serve starts its agent; a pass leaves it in review. The button, `flai accept --resolve`, and the orchestrator's resolve stay.
2. **The notification.** flai serve sends the dashboard the channel notification `resolve` `{project, story, step, verdict?, outcome?}`, with step `rebase`, `close-out`, or `ended`, as a resolve job starts its rebase, starts its close-out, and ends. The dashboard forgets its `board.get` answer on it, and `/api/events` sends `{type: 'resolve', story, step}`, on which the board page reloads the board and the merge queue.
3. **The reuse.** `flai verify S-nnnn --as-acceptance` without `--sync-only` (refused with `--last` and `--job`) reuses a passing tier across a rebase, with the story's patch id unchanged, unless main's new paths that overlap the story's change set by ADR-0303's rule select it, in place of every path main brought in. The sync step of a full run is unchanged. flai serve sets `CLOSE_OUT_RESOLVE_REUSE=1` beside `CLOSE_OUT_RESOLVE=1` for a resolve job only; `scripts/close-out.sh`, the repository's and the template's, pass `--as-acceptance` to every round's `flai verify --record-issues` only under it, and the container close-out passes it for a resolve job. The sync, check, and narrative steps still run, and the record holds a passing verdict at the rebased head.
4. **The card.** `board.get` gives a story card `rebase` `{step, tier?, round?, rounds?, job?}`: `rebasing` while a resolve job, or a state job's rebase step, rebases; `closing out`, with the tier and, from round 2, the round and rounds, while the resolve job's close-out runs; and for a story in progress whose last resolve job sent it back on a thread still open, `resolving conflicts` when the rebase stopped on conflicts, else `fixing` with tier the step it stopped at. The card reads "rebasing", "rebasing: closing out <tier> (round N of M)", "rebasing: resolving conflicts", or "rebasing: fixing <step>", in the info colour while the job works and the warn colour once it sent the story back, with the job's id on hover.

This refines ADR-0313, whose job now also starts on flai serve's own request and notifies the dashboard, and ADR-0330, whose overlap rule now also chooses the tiers a resolve job's close-out runs again.

## Consequences

- Every acceptance now rebases every story in review behind main, with no button and no model. The cost is bounded by the reuse: a story whose code the rebase did not change and that main's paths do not overlap runs only the cheap steps.
- An agent starts only on a conflict or a failed step, as ADR-0313 says; the card shows which while the thread is open.
- ADR-0330 rejected applying the overlap rule to every round's reuse because it changed what every close-out reuses, the agent's before review included. It now applies to resolve jobs only: a resolve job moves no story to review and merges nothing, and the acceptance judges main's paths by the same rule anyway. A close-out job, and the agent's close-out before review, keep ADR-0156 §3: a story moving to review contains main.
- The template's `scripts/close-out.sh` passes `--as-acceptance` to the record run only under `CLOSE_OUT_RESOLVE_REUSE=1`, which only a flai serve that takes the flag sets, so a newer template never sends it to an older flai.
- The card's tier refreshes only at the three notifications or another board reload, so a close-out that moves from one tier to the next shows the tier it started with until then.
- What the overlap rule misses, a change carried through a chain of packages, can reach main from a resolve job's story as ADR-0330 says; the merge queue's batch and CI find it there.

## Alternatives considered

- **A host action or a setting to turn it on.** The operator asked for no prompt, and the job never merges or accepts anything: it leaves the story in review or sends it back, so there is nothing to permit.
- **Rebase in the acceptance only.** The acceptance would then wait for the close-out at the rebased head, minutes per story, and an agent's conflict would surface only when the operator tried to accept.
- **Have the dashboard poll the board for the card's step.** Polling costs a `board.get` per tab per interval and lags; the notifications reach the board at each step change for nothing in between.
