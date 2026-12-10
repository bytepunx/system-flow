---
id: ADR-0363
title: "Every acceptance writes the generated files again in the main checkout from the files it is about to commit, and its acceptance commit carries those that differ from the head's"
status: accepted
date: 2026-12-10
supersedes: []
superseded_by: []
refines: [ADR-0228, ADR-0248, ADR-0286]
---

# ADR-0363 Every acceptance writes the generated files again in the main checkout from the files it is about to commit, and its acceptance commit carries those that differ from the head's

## Context

[ADR-0228](0228-flai-generates-the-adr-index-from-the-adr-files-and-checks-the-issues-summary.md) makes `design/issues/summary.md` and `design/adrs/README.md` files flai generates from their folders. It also has `flai check` report `issues.summary` and `adr.index` when one differs from what its folder renders. [ADR-0286](0286-a-rebase-that-wrote-a-generated-file-again-at-a-stop-writes-every-generated.md) writes both again at a story branch's head after a rebase that stopped on one. [ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md) has every acceptance commit the main checkout's uncommitted files under `wip`, `design`, and the shared paths. They go with the acceptance commit, or in a commit of their own before the merge when the story's change would overwrite one.

An acceptance can still land a generated file that does not match its folder. Nothing writes the file again from the files the acceptance commit combines: the branch's, merged, and the main checkout's uncommitted shared set. [I-0419](../issues/I-0419-flai-check-finds-issues-summary-outside-the-story-at-close-out.md) is that case:

- S-0811's branch wrote the summary at its fold (`9be71771d`) from its own issue files. They held I-0390 at count 1.
- The analyzer had meanwhile bumped I-0390 to count 2 in the main checkout, uncommitted.
- S-0811's acceptance (`716793afe`) committed that bump from the shared set beside the branch's summary. Main was left with a summary that does not match its issue files.
- Every close-out after it found `issues.summary` outside its story, as S-0850's did (`e38a7e6`), until a later story's close-out wrote the summary again.

[I-0266](../issues/I-0266-flai-check-finds-issues-summary-outside-the-story-at-close-out.md) was the same rule. ADR-0286 fixed only its stop case.

## Decision

**Every acceptance writes the generated files again in the main checkout from the files it is about to commit, and its acceptance commit carries those that differ from the head's.** This refines ADR-0286, ADR-0248, and ADR-0228. The rest of each stands.

1. **When.** At step 3 of every acceptance that commits in a git checkout: by hand, from the dashboard, by the orchestrator, under pull-request acceptance, and as the merge queue's landing (`flai accept --batch`). It runs once the story's branch is merged, the item is done and archived, and before the lint fix and the staging of the acceptance commit.
2. **What.** Each generated file `issues.Generated` names: the issues summary, written from the issue files, and the ADR index, written from the ADR files. Each is written from the files as the main checkout has them then: the merged branch's and the uncommitted shared set together. A generated file the head does not have is not written, as in ADR-0286.
3. **What counts as a difference.** It is ADR-0286's comparison: the summary's `updated:` line is left out, as the `issues.summary` check leaves it out. A file whose new content equals the head's is put back as the head has it, so an acceptance that changes no row commits no new `updated:` line.
4. **The commit.** A file that differs is under the design folder, so it is in the shared set. The acceptance commit stages it with the rest, after the lint fix has run over it. No commit of its own is made.
5. **Failure.** A file that cannot be written is logged at `warn`, and the acceptance goes on. The merge is made by then, and the check reports the stale file, which a later close-out writes again.
6. **One code path.** The loop that writes the generated files again and puts back those equal to the head's is shared by ADR-0286's rebase and the acceptance. The rebase then commits what differs on the branch; the acceptance leaves it to its own commit.

## Consequences

- No acceptance leaves main with a summary or an ADR index that does not match its folder. So no close-out after it finds `issues.summary` or `adr.index` outside its story for this cause.
- An acceptance whose combined files change a row of either file commits the file written again. One that changes no row commits it as before.
- A stale generated file already on main is mended by the next acceptance, whatever story it accepts.

## Alternatives considered

- **Write the generated files again only after the commit of the shared set before the merge.** That covers only the acceptances whose story's change overwrites an uncommitted file. In I-0419 it did not, so the shared set went with the acceptance commit.
- **Leave the generated files out of the shared set and write them only on branches.** The analyzer, `flai issue bump`, and `flai adr new` in the main checkout write them there between landings, and ADR-0248 lands that work.
- **Have the close-out fix `issues.summary` outside the story with `flai check --fix`.** The finding would then land on an unrelated story's branch, a commit outside its claim, and the stale file would stay on main until such a story came.
