---
id: ADR-0415
title: "At a head that descends from the reported commit on the same base commit, flai verify runs again only the tiers the paths changed between the two commits select, a covered tier by itself, and reuses the rest"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0156, ADR-0312, ADR-0342]
---

# ADR-0415 At a head that descends from the reported commit on the same base commit, flai verify runs again only the tiers the paths changed between the two commits select, a covered tier by itself, and reuses the rest

## Context

A close-out that follows one more commit on the story's branch runs every tier again. `flai verify` judges each suite whole: at another head it reuses the suite only when the branch's own patch id and the suite's fingerprint are the ones recorded ([ADR-0156](0156-a-close-out-that-main-outran-syncs-and-verifies-again-at-most-three-rounds-and.md) §2, [ADR-0342](0342-the-close-out-s-sync-step-its-last-check-its-reuse-across-a-clean-rebase-and.md) §6, [ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §7). Any commit that changes a file changes the patch id, so a fix of one sentence in a document costs what the first close-out cost.

S-1048 ran five close-outs of about seven minutes each. In the last one the `flaiover` tier took 7m45.5s of 7m53.8s. Three of its commits between close-outs changed documents alone, which no `flaiover` test reads but one: `design/system/flaiover-dashboard.md`, which the tier `design-routes` checks with one test file, and which `flaiover` covers.

git can answer exactly which paths changed between the reported commit and the head, when the head descends from it. The tiers' `paths` say which tiers those paths reach. The question is when that is enough to keep a pass, and what a tier that another covers does then.

## Decision

At a head that descends from the commit a suite's entry was recorded at, on the same base commit, `flai verify` runs again only the tiers that the paths changed between the two commits select, and reuses the rest.

1. **When the rule applies.** It is judged for each suite against that suite's own entry in the report, and it applies when all of these hold:
   - the entry's commit is an ancestor of the head, and not the head;
   - the entry has the same main branch at the same base commit;
   - the worktree had nothing uncommitted in the run that made the entry, and has nothing now, since a report made over uncommitted changes proves nothing about its commit;
   - the project's tiers are declared as they were;
   - git can list the paths changed between the two commits.

   In every other case ADR-0156 and ADR-0342 decide, as they did. An amend and a rebase are such cases: the head does not descend from the reported commit.
2. **What runs again.** Each tier whose `paths` match a path changed between the two commits runs again. A deleted file counts, and so do both names of a renamed one. The match is on `paths` alone: a tier they match runs again even when its placeholders come to nothing for those paths. A tier with no `paths` runs again after any change. A tier the entry shows failed, not reached, or left to the merge queue runs, and so does one the entry does not hold. Every other tier is reused, with the time of the run that ran it, however many commits ago that was.
3. **What a tier that runs again is given.** It runs with the command it would have in a full run: `go-test` runs for the packages of the branch's whole change, not only for those changed since the report.
4. **A tier that another covers.** When the new commits select a covered tier and not the tier that covers it, the covered tier runs by itself, and the covering one is reused. When they select both, or the covering tier runs for another reason, the covering tier runs and the covered one is skipped, as before. ADR-0342 §5 runs the covering tier again when main's new paths select a tier it covers, and stays so for a rebase. The two cases differ: there the branch meets another main, whose change was never tested with the branch, and the covering tier is the wider test of the two together. Here one line of commits gained one more, the covering tier passed on all of it but the new paths, and its `paths` say those do not reach it.
5. **The gate on the tiers.** The suite's fingerprint also hashes the filled commands of its selected tiers. One more markdown file in the `markdown` tier's `{files}` changes it and would send back the whole `static` suite. So each suite's entry records a hash of the project's declared tiers beside the fingerprint, and this rule compares that hash. Each tier is compared with its own entry, not with the suite's list of tiers. A changed declaration sends back every suite, as before. An entry without the hash, from an older flai, reuses nothing by this rule.
6. **Where the rule does not apply.** `--fresh` reuses nothing, as before. A run with `--as-acceptance`, which a rebase and resolve job asks for, does not use the rule. Neither does a run for a story in a state whose entry runs something, the workflow file's `runs`, such as a lane that runs the `integration` suite. The entry marks each tier reused by this rule as carried, and the mark stays until the tier runs. A run in such a state does not reuse a carried tier either, nor take a recorded verdict that holds one. Nor does an acceptance by hand from the validating lane take a carried tier of the suites the lane's `runs` names for their pass at the head: it needs the lane's own job, or a run that ran them there. Every other gate of the acceptance, and the merge queue, reads a reused tier of a report at the head as it did.
7. **What the report says.** A tier run again carries a note naming the commit the new commits follow and the first paths that select it. The first tier reused by the rule carries a note naming the commit it passed at. Each reused tier has `reused_from`, as before.
8. **The steps before the tiers** run in every round, as before.

This refines ADR-0156 §2, whose first condition for a reuse at another head is the same patch id; ADR-0342 §6, which kept the patch-id gate and the fingerprint gate as they were; and ADR-0312 §7, whose entry for a suite gains the hash of the declared tiers and the carried mark. An entry in the record that ran none of its tiers leaves the one before it in place, as ADR-0312 §7 has it; a tier skipped for one that was not reached now counts as not run there too, so a close-out that stops at `flai check` no longer costs the next one every tier.

## Consequences

- A close-out after a commit of documents alone runs `markdown`, and `design-routes` when the document is one it checks, and reuses `flaiover` and `go-test`.
- A tier keeps its pass on the word of its `paths`. A test that reads a file outside its tier's `paths` is not run again when that file changes. The fix for such a tier is to widen its `paths`. The `integration` suite, whole in the validating lane, is what catches it in this repository, for a Go test. The lane runs no Go lint and no `flaiover` tier.
- A reader of the report can meet a covered tier that passed beside a covering tier that was reused.
- A commit followed by a rebase in one step still makes a full run, since the base commit differs. About half of the close-outs that follow a commit are such ones.
- A verdict at the head can rest on passes of several earlier commits. Each step says which run it comes from, and `flai verify <story> --fresh` runs them all.

## Alternatives considered

- **Run `go-test` only for the packages changed since the report.** A package that imports a changed one would need `{importers}`, and the report would then hold a pass of a part of the branch's packages under the tier's name. The saving is a minute at most.
- **Judge the branch's change path by path across a rebase too.** ADR-0156 asks that a verdict hold for the branch with the main branch it contains. With both sides changed, two sets of paths would have to be judged together. That is another decision, and nothing here prevents it.
- **Run the covering tier again whenever a covered one is selected, as across a rebase.** In this repository a sentence in `flaiover-dashboard.md` would then still cost the whole `flaiover` tier, which is the cost this rule is for.
- **Compare the fingerprint, as today.** It is simpler, but a new markdown file, or a new Go package, would send back its whole suite.
- **Drop the reported tiers' clean condition.** A close-out often starts with something uncommitted. Its report then names a commit that does not hold what it tested.
