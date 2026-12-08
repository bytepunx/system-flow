---
id: ADR-0342
title: "The close-out's sync step, its last check, its reuse across a clean rebase, and the acceptance's verify_behind_main leave out of main's new paths every folder flai writes, not the wip folder alone, and a round reuses every tier main's new paths do not select, wherever it stands in the order"
status: proposed
date: 2026-12-08
supersedes: []
superseded_by: []
refines: [ADR-0135, ADR-0156, ADR-0291]
---

# ADR-0342 The close-out's sync step, its last check, its reuse across a clean rebase, and the acceptance's verify_behind_main leave out of main's new paths every folder flai writes, not the wip folder alone, and a round reuses every tier main's new paths do not select, wherever it stands in the order

## Context

[I-0444](../issues/I-0444-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md) measures what the close-out's rounds cost. Of 14 close-out jobs from 2026-12-02T20:00Z, five ran two or three rounds, seven extra rounds in all, each the 11 to 14 minutes the `integration` tier takes. The analysis in [2026-12-07-all.md](../analysis/2026-12-07-all.md) found two causes, both in `flai/internal/verify/story.go`.

1. **Only `wip/` is passed over.** The sync step ([ADR-0135](0135-the-sync-step-of-flai-verify-and-the-close-out-s-last-check-pass-over-commits.md)) and main's new paths for the reuse ([ADR-0156](0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md) §2) leave out only paths under the manifest's `wip` folder. flai writes three more folders: the design folder's `digest`, `analysis`, and `issues` ([ADR-0284](0284-the-touches-drift-leaves-out-the-folders-flai-writes-wip-and-the-design-folder.md)). The curator writes digest entries after every acceptance ([ADR-0199](0199-the-curator-runs-after-acceptances-coalesced-and-on-digest-schedule-marks.md)), and every acceptance commits them ([ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)). S-0872's round 2 on 2026-12-05 was started by two commits whose only paths outside `wip/` were five digest entries. S-0866's round 2 was started by the analyzer's report and issue.
2. **Every tier after the first sent back runs again.** ADR-0156 §2 reuses only the tiers before the first one main's new paths select: "every tier after it runs again too". The `markdown` tier selects `**/*.md` and stands before `flaiover`, `integration`, and `smoke` in the manifest's `tests`. So S-0872's five digest entries sent back `flaiover` (4m01s), `integration` (12m27s), and `smoke` (39s), though no path of theirs matched.

ADR-0156 left `wip/` out of main's new paths for the same reason: "the markdown tier's `**/*.md` would otherwise send back every tier after it on each of flai's replans". ADR-0135's reasons hold for flai's other folders as they hold for `wip/`. flai writes them in the main checkout. The tiers that read the whole repository scope themselves to the story and report what lies outside it as notes ([ADR-0085](0085-a-close-out-s-flai-check-reports-findings-outside-the-story-as-notes-and.md)). Acceptance merges the commits as it merges any other.

## Decision

Main's new paths leave out every folder flai writes, and a round reuses every tier they do not select.

1. **flai's folders.** They are the folders `storygit.FlaiFolders` names from the manifest (ADR-0284): the `wip` folder, and the design folder's `digest`, `analysis`, and `issues`. One function names them for the touches drift and for verify alike.
2. **The sync step and the last check.** The sync step of `flai verify`, and so `flai verify --sync-only`, the close-out's last check, passes when every path the main branch changed since the branch left it lies under one of flai's folders and the branch changes none of them. Its note names the commits it passed over, as ADR-0135 §1 says, and says they change only flai's folders. Any other commit fails the step as now, naming `flai stream sync`.
3. **Main's new paths for the reuse.** Across a clean rebase, the paths main brought in between the two merge bases leave out those under flai's folders that the branch does not change, in place of the `wip` folder's alone.
4. **The acceptance's gate.** `MainPathsSince`, which the acceptance's `verify_behind_main` reads ([ADR-0291](0291-every-acceptance-but-the-merge-queue-s-landing-waits-for-a-flai-verify-over.md) §2, [ADR-0303](0303-an-acceptance-s-verify-behind-main-sends-back-only-the-tiers-selected-by-the.md) §2), leaves them out the same way. A path the branch changes is kept in all three places: a branch that records or closes an issue, or rewrites `design/issues/summary.md`, still syncs over main's change to it.
5. **The reuse, tier by tier.** A round across a clean rebase reuses each tier the last run passed or reused, unless main's new paths select it, or select a tier it covers in this run. That holds wherever the tier stands in the order: a tier after one main's paths send back is reused when they do not select it. The run runs the tiers sent back, and those the last run did not pass, in the manifest's order, and the report lists every tier in that order, reused or run. A tier reused after a tier that fails stays reused: its pass at the same patch stands. The note on the first tier run again names the tiers main's paths sent back and the paths, as now; the note on the first tier reused names why.
6. **Unchanged.** ADR-0156 §3 stands: every tier main's change can reach runs again at the head that goes to review. The patch-id gate, the fingerprint gate, `--fresh`, the three rounds, and the `rebase`, `sync`, `narrative`, and `check` steps, which always run, are as ADR-0156 says. A resolve job still judges main's paths by the overlap rule (ADR-0338 §3).
7. **The definition of done.** The story's branch contains the main branch but for commits that change only paths under flai's folders that the branch does not change, in this repository's `work-management.md` and the template's.

This refines ADR-0135, whose step passed over `wip/` alone; ADR-0156, whose reuse stopped at the first tier main's paths selected; and ADR-0291, whose gate left out `wip/` alone.

## Consequences

- An acceptance, a publish, or a curator run whose commits outside `wip/` touch only the digest, an analysis report, or an issue starts no round. S-0872's and S-0866's second rounds would not have run.
- A round started by an acceptance that changes only documents runs the `markdown` tier again and reuses `flaiover`, `integration`, and `smoke`. A round started by an acceptance that changes `flai/**` still runs `integration` and `smoke` again, as ADR-0156 §3 asks.
- A story goes to review behind main by commits to flai's folders. Acceptance merges them; they cannot conflict, since the branch changes none of their paths.
- A digest entry, an analysis report, or an issue on main is checked by the main checkout's own `flai check` and lint, and by the next close-out whose story changes it, not by a close-out that passes over it. flai writes and lints those files itself (ADR-0318, ADR-0328).
- The report of a round can list a run tier between two reused ones. Readers of the report that took the reused tiers to be a prefix take them by state instead.
- The template's `scripts/close-out.sh` is unchanged: the rule lives in `flai verify`.

## Alternatives considered

- **Part 1 alone: flai's folders, keeping the reuse a prefix.** It removes the rounds that flai's own commits start, but an acceptance that changes a document still sends back every tier after `markdown`, about 17 minutes, for nothing those tiers read.
- **The overlap rule of ADR-0303 for every close-out's reuse.** ADR-0338 kept it to the resolve job, since a story moving to review should contain main tested at its head (ADR-0156 §3). This ADR keeps that.
- **Move the `markdown` tier to the end of the manifest's `tests`.** It fixes one ordering in this repository and leaves the rule as fragile in every other project.
- **Hold flai's writes on main while a close-out runs.** Rejected for `wip/` in ADR-0135: it couples every writer to every close-out.
