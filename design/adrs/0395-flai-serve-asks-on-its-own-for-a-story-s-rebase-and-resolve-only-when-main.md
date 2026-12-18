---
id: ADR-0395
title: "flai serve asks on its own for a story's rebase and resolve only when main changed a path the story's branch changes or the acceptance's verify_behind_main would send back a tier, judged by the gate's own function, and its asked line names those paths"
status: accepted
date: 2026-12-18
supersedes: []
superseded_by: []
refines: [ADR-0338]
---

# ADR-0395 flai serve asks on its own for a story's rebase and resolve only when main changed a path the story's branch changes or the acceptance's verify_behind_main would send back a tier, judged by the gate's own function, and its asked line names those paths

## Context

[ADR-0338](0338-flai-serve-asks-for-rebase-and-resolve-on-its-own-for-each-story-in-review.md) §1 has flai serve's verify pass ask for a rebase and resolve of each story in review whose branch lacks commits of main that change paths outside `wip/`, or `wip/` paths the branch changes too: the sync step's rule as [ADR-0135](0135-the-sync-step-of-flai-verify-and-the-close-out-s-last-check-pass-over-commits.md) gave it. That rule asks for much more than the acceptance needs. A digest entry, an analysis report, an issue file, or a change to a package the story neither changes nor imports each costs a story in review a full close-out, about 13 minutes for one that changes `flai/`.

On 2026-12-11, from 06:19 to 08:56, S-0940 was asked for six times. Each `asked` line began with digest entries, such as `design/digest/D-0554-...`, although the acceptance's `verify_behind_main` leaves `design/digest/` out ([ADR-0342](0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md) §4). The acceptance itself waits only on `verify_behind_main`, which judges only the main paths that overlap the story's change set ([ADR-0303](0303-an-acceptance-s-verify-behind-main-sends-back-only-the-tiers-selected-by-the.md)).

## Decision

flai serve asks on its own for a story's rebase and resolve only when its acceptance would stop on what main brought in, judged by the acceptance gate's own function.

1. **One function.** `lookBehind` judges each story in review behind main with `verify.BehindMainWhen`, the function the acceptance preview's `verify_behind_main` calls, with the suites the workflow's acceptance needs and whether the merge queue can batch. So it reads the same paths, main's since the story's last passing `flai verify`; the same leave-outs, flai's folders but for the paths the branch changes (ADR-0342 §4); and the same overlap rule (ADR-0303). Its result gains `Reported`, a passing report was read, and `Shared`, the paths of main's among those that the report's change set holds.
2. **When it asks.** It asks when main brought in a path the story's branch changes, so that its rebase could stop, whatever the merge queue does. It also asks when the gate would send back a tier, or cannot tell what main's paths send back, so that it never opens unread; but not while the operator's acceptance would enqueue the story, the merge queue batching and not held, since the preview then lists no `verify_behind_main` and the batch runs every tier again ([ADR-0308](0308-while-the-merge-queue-batches-and-is-not-held-the-acceptance-preview-lists.md)). Otherwise it asks for nothing.
3. **With no passing verify.** A story in review with no passing report, which the gate cannot judge, keeps the old rule, widened from the `wip` folder to flai's folders: it is asked for when main brought in a path outside them, or one under them that its branch changes too.
4. **The asked line.** The journal's entry under method `resolve.job` with outcome `asked` names the paths that made the request: those the branch changes too, or those overlapping its change set with the tiers they send back, or why the gate cannot tell, in place of every path outside `wip/`.
5. **Unchanged.** Everything else in ADR-0338 §1 stands: the 30-second look, once per story per head of main, the skips for a job running, a request waiting or held, the merge queue's hold, a thread ([ADR-0376](0376-flai-serve-asks-for-no-rebase-and-resolve-of-its-own-for-a-story-in-review-that.md)), no worktree, a rebase waiting, and an upgrade's drain. The gate itself, the job, and its close-out are unchanged.

This refines ADR-0338 §1, whose request followed the sync step's rule.

## Consequences

- An acceptance, a curator run, or an analyzer run whose commits touch only the digest, an analysis report, an issue, or a part of the code a story in review neither changes nor imports starts no rebase and resolve of that story. None of S-0940's requests on 2026-12-11 would have been made for the digest entries its `asked` lines began with.
- A story in review may stay behind main by commits that do not overlap it. Its acceptance rebases it and lands it on its last verify, as ADR-0303 says.
- A story whose change set main changes is still asked for once per head of main, and its job's conflicts reach its agent while it waits for review, not at the acceptance.
- Each look reads the story's verify record and main's paths since it, and parses the Go files among them, for each story in review behind main and not yet asked for at that head. That is a few git calls per story every 30 seconds.
- While the merge queue batches, a story whose overlap sends back only tiers is left to the batch; one whose rebase could stop is still rebased early.

## Alternatives considered

- **Keep the sync step's rule, widened to flai's folders.** It removes the digest and issue requests but still asks for every change to code the story does not touch, which ADR-0303 found to be most of them.
- **Copy the gate's paths, leave-outs, and overlap into serve.** Two copies of one rule drift; one function keeps the request and the acceptance agreeing.
- **Ask only when the gate sends back a tier.** A rebase that would stop on a path both sides change would then surface only at the acceptance, which sends the story back to its agent then rather than while it waits.
