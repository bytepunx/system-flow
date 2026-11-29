---
id: ADR-0323
title: "A tier's queue and when are read as the workflow file's suites: a suite all of whose tiers are queue tiers without when is left out of the move to review's verify, the batch runs every suite, a queue tier that gives when keeps both, and once a project's file names suites a queue without when is ignored"
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
refines: [ADR-0174, ADR-0221, ADR-0233, ADR-0312]
---

# ADR-0323 A tier's queue and when are read as the workflow file's suites: a suite all of whose tiers are queue tiers without when is left out of the move to review's verify, the batch runs every suite, a queue tier that gives when keeps both, and once a project's file names suites a queue without when is ignored

## Context

[ADR-0174](0174-while-the-merge-queue-can-batch-flai-verify-and-the-close-out-leave-the-test.md) gave a test tier `queue: true`: while the merge queue can batch, `flai verify` and the close-out leave it to the batch, which runs it. [ADR-0233](0233-while-the-merge-queue-can-batch-the-close-out-runs-a-queue-tier-whose-when.md) gave a queue tier `when`, path patterns: the close-out runs the tier anyway when a pattern matches the story's claim or a path its branch changes. [ADR-0221](0221-while-the-merge-queue-can-batch-a-hand-acceptance-is-refused-until-the-queue.md) refuses a hand acceptance until the queue tiers ran at the story's head (`queue_tiers`).

[ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) moved the same choice into the workflow file. A tier belongs to a suite. The `verify` of a transition names the suites a move by it needs, and the close-out runs the suites the moves out of the story's state need. `verify_at.batch` names the suites the batch runs. Since S-0807 to S-0812 every step reads the file. So the keys and the file now say the same thing twice. §8 kept the keys' meaning "until a project's file names suites for `batch`", and left their retirement to a story of its own, this one.

The file has no path condition, so `when` has no exact counterpart. In this repository `integration` and `smoke` carry `queue: true` and `when: ["flai/**", "template/**"]`, so a story that touches `flai/` or `template/` runs both at its close-out, which the operator chose because a fifth of the batches sent a story back (ADR-0233).

## Decision

A tier's `queue` without `when` is read as the workflow file's suites. A suite whose tiers are all left to the batch is left out of the move to review's `verify`; any other suite stays in it; the batch runs every suite. A `queue` tier that gives `when` is left out of the migration and keeps both keys, honoured whatever the file says, since the file cannot say what `when` says. `flai check` advises a manifest that sets `queue` without `when` of the lines to write in its place, `flai upgrade` writes them into the workflow file it adds, and once a project's file names suites a `queue` without `when` is ignored.

### 1. The mapping

The lines that stand in place of the keys are the baseline's (ADR-0312 §8) with one change, on the transition from in-progress to review:

- A suite is **left to the batch** when it has a tier that is not `manual` and each such tier gives `queue: true` and no `when`.
- Every other suite stays in that transition's `verify`: one with no queue tier, one with a queue tier that gives `when`, and one that mixes a queue tier with one that is not.
- When no suite is left to the batch, `verify` stays `{suites: all, severity: warn}`. Otherwise it is `{suites: [<the suites that stay>], severity: warn}`, in the order the manifest first names each suite. When every suite would be left to the batch, it stays `all`, since a `verify` names at least one suite and a move whose transitions give none runs every suite.
- `verify_at.batch` stays `all`: the batch ran every tier its paths select, queue tiers included (ADR-0174), and still does.
- The acceptance's `verify` stays `all`, so its gates judge what they judged.

**A `queue` tier that gives `when` is left out of the migration** (TH-1336). The file has no path condition, so it cannot say what `when` says: that the close-out runs the tier for a story whose claim or changed paths match, and leaves it to the batch otherwise. Keeping its suite in the move to review would run the tier at the close-out of a story `when` does not match, such as one in this repository that changes only `scripts/integration.sh`, or only a shell script under `scripts/`, which ran it only in the batch; leaving it out would stop running it at the close-out of the stories `when` matches. So such a tier keeps `queue` and `when`, honoured as ADR-0174, ADR-0221, and ADR-0233 say, whatever the workflow file says, until a path condition on `verify` stands in for `when`, which a story of its own proposes. Its suite stays in the move to review's `verify`, where its `when` still leaves it to the batch for a story it does not match: the move's `verified` rule counts a tier left to the merge queue as held (S-0807).

A queue tier in a suite with tiers that are not queue tiers cannot be left out alone, since `verify` names suites. Its suite stays in, and `flai check`'s advice says to give the tier a suite of its own to leave it to the batch.

### 2. Which a project runs: the keys or the file

- **Keys honoured.** While the project's workflow reads as the baseline's, its file giving none of ADR-0312's keys or the project having no file (`Workflow.UsesSuiteKeys` false, D-0669), flai honours `queue` and `when` as ADR-0174, ADR-0221, and ADR-0233 say, so a project that still sets them runs what it ran before.
- **The file decides.** Once the project's file gives any of the keys, flai reads each tier that gives `queue` and no `when` as if it gave no `queue`: the close-out runs it as the file's `verify` says and leaves it to no batch. A `queue` tier that gives `when` keeps both, honoured as above (§1). `queue_tiers` judges only the tiers still honoured, and blocks nothing when there are none; the acceptance's `verify_suites` and `verify_behind_main` (S-0808) gate beside it. A project that names suites in its file and sets neither key runs what its file says.

This is ADR-0312 §8's "until a project's file names suites", read as any of the keys and not `verify_at.batch` alone: a file that names suites for a move but none for the batch has a batch that runs no tier, and a tier left to it would never run.

### 3. The check

`flai check` advises each tier that sets `queue` without `when`, with an advisory warning, `manifest.tests-retired`, on its `queue` line, which `--strict` passes over, so that a project that still sets it is not refused. While the keys are honoured it says the key is retired and gives the lines of §1 to write into `design/workflows/board.md` in its place, then to remove `queue`. Once the file decides it says `queue` is ignored and to remove it. A `queue` tier that gives `when` is not advised (§1). `manifest.tests` still refuses a `when` without `queue`, an empty or invalid pattern, and `queue` on a `manual` tier.

### 4. Upgrade

When `flai upgrade` adds the template's workflow file to a project that has none (ADR-0307 §4), and a tier of the project's manifest sets `queue` without `when`, it writes the file with §1's `verify` on the move to review in place of the template's, and says so. A `queue` tier that gives `when` changes nothing it writes or says. A project's own file it never writes, as before: there the check's advice stands.

### 5. What it supersedes

- **ADR-0174**: the `queue` key without `when` as the way a project leaves a tier to the batch, superseded by the file's `verify` and `verify_at.batch`. For such a tier its condition "while the merge queue can batch" goes with it: a suite the file leaves out of the move to review is left out whether or not the queue can batch, and the acceptance's `verify` then sends the story's close-out in review to run it (S-0808). `flai verify --all`, which runs every suite's tiers, stays.
- **ADR-0233**: nothing yet. `when` and the `queue` it qualifies stand until a path condition on `verify` can say what they say (§1).
- **ADR-0221**: the `queue_tiers` blocker and `--without-queue-tiers` hold only for the tiers still honoured: every queue tier while the file names no suites, and a queue tier that gives `when` after.

All three still govern a project whose keys are honoured under §2, and every `queue` tier that gives `when`, so none is marked superseded whole.

## Consequences

- This repository's `integration` and `smoke` give `when`, so they keep `queue` and `when` beside its workflow file, which is the template's, and every step runs what it ran before: their close-out for the stories `when` matches, the batch for every story (TH-1336).
- A project that keeps a `queue` without `when` and adds a file with any of ADR-0312's keys stops leaving that tier to the batch, unless its file does so. The check says so on each such tier.
- The keys stay in the manifest's schema, parsed and checked: `queue` without `when` until a later release removes it, and `queue` with `when` until a path condition on `verify` stands in for them.

## Alternatives considered

- **Derive the workflow from the keys and run it while they are set.** The derived file has no condition for "while the merge queue can batch", and none for `when`, so a project that still sets the keys would not run what it ran before.
- **Leave a queue tier with `when` to the batch.** This repository would stop running `integration` and `smoke` at the close-out of the stories that touch `flai/` and `template/`, which ADR-0233 made it do.
- **Keep a `when` tier's suite in the move to review and retire `when`.** This decision's first version. It errs towards running a tier, but runs one where it did not run before: the operator chose on TH-1336 to keep the migration exact.
- **A path condition on `verify` now.** It would carry `when` over exactly, but it adds to the workflow file a key ADR-0312 did not give it; a story of its own proposes it.
- **Honour the keys until the file gives `verify_at.batch`.** A file that names other suites but no batch would leave tiers to a batch that runs none.
