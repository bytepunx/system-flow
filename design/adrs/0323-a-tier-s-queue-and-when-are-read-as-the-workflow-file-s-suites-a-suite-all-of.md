---
id: ADR-0323
title: "A tier's queue and when are read as the workflow file's suites: a suite all of whose tiers are queue tiers without when is left out of the move to review's verify, the batch runs every suite, and once a project's file names suites the keys are ignored"
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
refines: [ADR-0174, ADR-0221, ADR-0233, ADR-0312]
---

# ADR-0323 A tier's queue and when are read as the workflow file's suites: a suite all of whose tiers are queue tiers without when is left out of the move to review's verify, the batch runs every suite, and once a project's file names suites the keys are ignored

## Context

[ADR-0174](0174-while-the-merge-queue-can-batch-flai-verify-and-the-close-out-leave-the-test.md) gave a test tier `queue: true`: while the merge queue can batch, `flai verify` and the close-out leave it to the batch, which runs it. [ADR-0233](0233-while-the-merge-queue-can-batch-the-close-out-runs-a-queue-tier-whose-when.md) gave a queue tier `when`, path patterns: the close-out runs the tier anyway when a pattern matches the story's claim or a path its branch changes. [ADR-0221](0221-while-the-merge-queue-can-batch-a-hand-acceptance-is-refused-until-the-queue.md) refuses a hand acceptance until the queue tiers ran at the story's head (`queue_tiers`).

[ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) moved the same choice into the workflow file. A tier belongs to a suite. The `verify` of a transition names the suites a move by it needs, and the close-out runs the suites the moves out of the story's state need. `verify_at.batch` names the suites the batch runs. Since S-0807 to S-0812 every step reads the file. So the keys and the file now say the same thing twice. §8 kept the keys' meaning "until a project's file names suites for `batch`", and left their retirement to a story of its own, this one.

The file has no path condition, so `when` has no exact counterpart. In this repository `integration` and `smoke` carry `queue: true` and `when: ["flai/**", "template/**"]`, so a story that touches `flai/` or `template/` runs both at its close-out, which the operator chose because a fifth of the batches sent a story back (ADR-0233).

## Decision

A tier's `queue` and `when` are read as the workflow file's suites. A suite whose tiers are all left to the batch is left out of the move to review's `verify`; any other suite stays in it; the batch runs every suite. `flai check` advises a manifest that still sets the keys of the lines to write in their place, `flai upgrade` writes them into the workflow file it adds, and once a project's file names suites the keys are ignored.

### 1. The mapping

The lines that stand in place of the keys are the baseline's (ADR-0312 §8) with one change, on the transition from in-progress to review:

- A suite is **left to the batch** when it has a tier that is not `manual` and each such tier gives `queue: true` and no `when`.
- Every other suite stays in that transition's `verify`: one with no queue tier, one whose queue tier gives `when`, and one that mixes a queue tier with one that is not.
- When no suite is left to the batch, `verify` stays `{suites: all, severity: warn}`. Otherwise it is `{suites: [<the suites that stay>], severity: warn}`, in the order the manifest first names each suite. When every suite would be left to the batch, it stays `all`, since a `verify` names at least one suite and a move whose transitions give none runs every suite.
- `verify_at.batch` stays `all`: the batch ran every tier its paths select, queue tiers included (ADR-0174), and still does.
- The acceptance's `verify` stays `all`, so its gates judge what they judged.

`when` keeps a queue tier's suite in the close-out. That is what ADR-0233 made it for: the story whose claim reaches what the tier tests finds its failures before review. What the file cannot say is the remainder: a story its `when` does not match whose paths still select the tier. Such a story ran the tier only in the batch, and now runs it at its close-out as well, as it would with the merge queue off. The mapping errs towards running a tier, never away from one.

A queue tier in a suite with tiers that are not queue tiers cannot be left out alone, since `verify` names suites. Its suite stays in, and `flai check`'s advice says to give the tier a suite of its own to leave it to the batch.

### 2. Which a project runs: the keys or the file

- **Keys honoured.** While the project's workflow reads as the baseline's, its file giving none of ADR-0312's keys or the project having no file (`Workflow.UsesSuiteKeys` false, D-0669), flai honours `queue` and `when` as ADR-0174, ADR-0221, and ADR-0233 say, so a project that still sets them runs what it ran before.
- **The file decides.** Once the project's file gives any of the keys, flai reads every tier as if it gave neither `queue` nor `when`. The close-out runs what the file's `verify` says, the batch what `verify_at.batch` says, and no tier is left `queued`. `queue_tiers` never blocks, since no tier is a queue tier; the acceptance's `verify_suites` and `verify_behind_main` (S-0808) gate in its place. A project that names suites in its file and sets neither key runs what its file says.

This is ADR-0312 §8's "until a project's file names suites", read as any of the keys and not `verify_at.batch` alone: a file that names suites for a move but none for the batch has a batch that runs no tier, and a tier left to it would never run.

### 3. The check

`flai check` advises each manifest that sets `queue` or `when` on a tier, with an advisory warning, `manifest.tests-retired`, on the tier's line, which `--strict` passes over, so that a project that still sets them is not refused. While the keys are honoured it says the keys are retired and gives the lines of §1 to write into `design/workflows/board.md` in their place, then to remove the keys. Once the file decides it says the keys are ignored and to remove them. `manifest.tests` still refuses a `when` without `queue`, an empty or invalid pattern, and `queue` on a `manual` tier, since a tier that gives them still parses.

### 4. Upgrade

When `flai upgrade` adds the template's workflow file to a project that has none (ADR-0307 §4), and the project's manifest sets `queue` or `when`, it writes the file with §1's `verify` on the move to review in place of the template's, and says so. A project's own file it never writes, as before: there the check's advice stands.

### 5. What it supersedes

- **ADR-0174**: the `queue` key as the way a project leaves a tier to the batch, superseded by the file's `verify` and `verify_at.batch`. Its condition "while the merge queue can batch" goes with it: a suite the file leaves out of the move to review is left out whether or not the queue can batch, and the acceptance's `verify` then sends the story's close-out in review to run it (S-0808). `flai verify --all`, which runs every suite's tiers, stays.
- **ADR-0233**: `when`, superseded by a suite's place in the move to review's `verify`.
- **ADR-0221**: the `queue_tiers` blocker and `--without-queue-tiers` hold only while the keys are honoured.

All three still govern a project whose keys are honoured under §2, until it removes them, so none is marked superseded whole.

## Consequences

- This repository's `integration` and `smoke` give `when`, so its file is the baseline's: its stories that touch `flai/` or `template/` run them at the close-out, and the batch runs every suite, as before. A story that changes `scripts/integration.sh`, or a shell script under `scripts/`, and nothing under `flai/` or `template/`, now runs `integration` or `smoke` at its close-out too, where it ran them only in the batch.
- A project that keeps the keys and adds a file with any of ADR-0312's keys stops leaving tiers to the batch, unless its file does so. The check says so on each tier.
- The keys stay in the manifest's schema, parsed and checked, until a later release removes them.

## Alternatives considered

- **Derive the workflow from the keys and run it while they are set.** The derived file has no condition for "while the merge queue can batch", and none for `when`, so a project that still sets the keys would not run what it ran before.
- **Leave a queue tier with `when` to the batch.** This repository would stop running `integration` and `smoke` at the close-out of the stories that touch `flai/` and `template/`, which ADR-0233 made it do.
- **A path condition on `verify`.** It would carry `when` over exactly, but it adds to the workflow file a key ADR-0312 did not give it, for one repository's remainder.
- **Honour the keys until the file gives `verify_at.batch`.** A file that names other suites but no batch would leave tiers to a batch that runs none.
