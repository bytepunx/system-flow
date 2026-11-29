---
id: S-0813
type: story
nature: feature
title: A tier's queue and when are read as the suites of the batch and the move to review, flai upgrade writes them into a project's file, and the two keys are retired
status: done
parent: E-0034
owner: alex
created: 2026-11-16T23:42:09Z
updated: 2026-11-29T08:26:06Z
transitions:
  - to: ready
    at: 2026-11-28T00:01:10Z
    by: orchestrator
  - to: in-progress
    at: 2026-11-28T01:32:32Z
    by: agent-S-0813
  - to: review
    at: 2026-11-29T08:25:20Z
    by: agent-S-0813
  - to: done
    at: 2026-11-29T08:26:06Z
    by: alex
blocked:
  - from: 2026-11-28T02:45:14Z
    until: 2026-11-28T03:10:01Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-28T03:10:30Z
    until: 2026-11-28T21:46:56Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-28T21:47:28Z
    until: 2026-11-28T21:47:28Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-28T21:52:36Z
    until: 2026-11-28T22:12:52Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-28T22:13:45Z
    until: 2026-11-29T00:07:08Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-29T00:19:29Z
    until: 2026-11-29T01:34:34Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-29T01:35:08Z
    until: 2026-11-29T01:44:25Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-29T01:44:42Z
    until: 2026-11-29T02:13:52Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-29T02:14:17Z
    until: 2026-11-29T02:23:05Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-29T02:23:21Z
    until: 2026-11-29T02:23:22Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-29T02:23:40Z
    until: 2026-11-29T02:50:12Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-29T02:50:41Z
    until: 2026-11-29T03:51:56Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-29T03:52:30Z
    until: 2026-11-29T07:08:58Z
    reason: awaiting the operator on TH-1336
  - from: 2026-11-29T07:09:24Z
    until: 2026-11-29T07:35:24Z
    reason: awaiting the operator on TH-1336
tags: [flai, template]
topics: [verify, workflow]
touches: [design/adrs/README.md, flai/internal/workflow/migrate.go, flai/internal/workflow/migrate_test.go, flai/internal/check/check_layout.go, flai/internal/check/tests_test.go, flai/internal/verify/manifest.go, flai/internal/verify/select_test.go, flai/internal/upgrade/upgrade.go, flai/internal/upgrade/upgrade_test.go, design/workflows/board.md, design/conventions/tooling.md, scripts/close-out.sh, template/root/scripts/close-out.sh, template/CHANGELOG.md, design/system/project-manifest.md, design/system/workflow.md, design/system/flai-cli.md, docs/operators/settings.md, docs/users/flai.md, design/adrs/0323-a-tier-s-queue-and-when-are-read-as-the-workflow-file-s-suites-a-suite-all-of.md, flai/cmd/accept_suites_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, design/conventions/code-quality.md, design/workflows/README.md, design/issues/I-0409-a-rebase-stops-on-a-go-test-file-where-two-stories-each-appended-a-test-at-the.md, design/issues/summary.md, design/issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md, docs/operators/index.md, design/issues/I-0429-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md]
after: [S-0808, S-0809]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 8517
  priced_by: harness
  turns:
    - day: 2026-11-28
      test_runs: 1
      work: 109
    - day: 2026-11-29
      ceremony: 2
      hand_edits: 1
      work: 111
  models:
    - model: claude-opus-5-5
      input: 882
      output: 250424
      cache_read: 126370186
      cache_write: 4122714
      cost: 60.6435
  strategic:
    - kind: planner
      seconds: 19
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 18
          output: 3503
          cache_read: 1976477
          cache_write: 38906
          cost: 0.7453
    - kind: orchestrator
      seconds: 125
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 40
          output: 311
          cache_read: 1693533
          cache_write: 163887
          cost: 0.5896
cost_of_delay:
  value: 137.06
  by: planner-S-0813
  at: 2026-11-16T23:48:49Z
forecast:
  duration: 1h30m
  delivery: 2026-11-28T03:23:00Z
  basis: "Its own forecast of 1h30m; 4th in the pull order with an in-progress limit of 3, behind S-0837, S-0844, S-0846, S-0835, S-0814 and S-0852."
  by: flai
  at: 2026-11-28T00:03:04Z
finalized:
  by: orchestrator
  at: 2026-11-16T23:56:27Z
---
# S-0813 A tier's queue and when are read as the suites of the batch and the move to review, flai upgrade writes them into a project's file, and the two keys are retired

## Goal

[ADR-0312](../../../design/adrs/0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §8. `queue: true` leaves a tier to the batch and `when:` runs it at the close-out anyway; with the file naming the suites of each step, the two keys say the same thing twice.

## Acceptance criteria

- [x] An ADR says how `queue` and `when` map onto `verify:` and `verify_at.batch`, and what of ADR-0174 and ADR-0233 it supersedes.
- [x] `flai check` advises a manifest that sets `queue` or `when` of the lines to put in the workflow file in their place.
- [x] A project that sets neither key and names suites in its file runs what the file says; one that still sets them runs what it ran before, until it removes them.
- [x] This repository's manifest and file are migrated with no change to what any step runs.

## Tasks
- T-3450 An ADR maps a tier's queue and when onto the workflow file's verify and verify_at.batch, and says what of ADR-0174 and ADR-0233 it supersedes
- T-3452 The workflow package derives, from a manifest's queue and when, the verify and verify_at.batch lines that stand in their place
- T-3455 flai check advises a manifest that sets queue or when of the workflow file's lines to write in their place
- T-3459 While a project's workflow file names no suites, flai honours queue and when as before, and once its file names suites it runs the file and ignores the keys
- T-3461 flai upgrade writes the lines a project's queue and when stand for into the workflow file it adds to a project that has none
- T-3464 This repository's manifest drops queue and when and its workflow file names the suites in their place, with no change to what any step runs
- T-3467 The manifest design, the settings index, the user guide, the reference, and the close-out scripts say queue and when are retired and name the workflow lines in their place
- T-3662 A queue tier that gives when is left out of the migration and stays honoured beside a workflow file, as the operator decided on TH-1336

## Notes

- After S-0808: the acceptance's gates must read the file before queue stops deciding them.
- After S-0809: the batch must read the file before queue stops deciding what it runs.

### Criterion 4 and `when` (TH-1336)

- The workflow file has no path condition, so `when` cannot be mapped onto it exactly. ADR-0323's first version kept a `when` tier's suite in the move to review, which would have run `integration` or `smoke` at the close-out of a story that changes only `scripts/integration.sh`, or only a shell script under `scripts/`.
- The operator chose on TH-1336 to keep it exact: a `queue` tier that gives `when` is left out of the migration and keeps both keys, honoured whatever the file says (ADR-0323 §1, amended in place). Only `queue` without `when` migrates.
- So this repository's `integration` and `smoke` keep `queue` and `when` beside its workflow file, the template's, and no step runs anything it did not run before. Criterion 4 holds with that: the file is migrated, and the manifest keeps what the file cannot say yet.
- The follow-up, a path condition on `verify` that lets `when` be retired, is proposed in I-0429.

### Planning

- `after`:
  - S-0808 writes the code that has the acceptance's gates (`queue_tiers`, `verify_behind_main`, and the queue's eligibility) read the accept transition's `verify:`. T-3459 makes the keys reach them only through that file.
  - S-0809 writes the code that has the batch read `verify_at.batch`. T-3459 and T-3461 retire the keys behind it.
  - S-0808 waits for S-0807, so S-0807's close-out reading of the transitions' suites is on main first. This story reads that too, and needs no `after` of its own for it.
- Touches. None was declared. `flai touches suggest` had nothing to start from, so each touch is from the design and the code layout, found by the explorer:
  - Design: ADR-0312 §8 and the criteria give the ADR files (`design/adrs/README.md`, ADR-0174, ADR-0233), `system-flow.yaml`, and `design/workflows/board.md`. The main checkout has no `design/workflows/board.md` yet, so T-3464 creates it.
  - Layout:
    - `queue` and `when` are parsed in `flai/internal/manifest/manifest_tests.go`. Nothing there changes, so it is not a touch.
    - They are copied in `flai/internal/verify/manifest.go`, selected in `flai/internal/verify/select.go` (`SelectStoryLeavingQueue`), and read by `flai/internal/verify/story.go` (`QueueTiersNotRun`).
    - The check findings are in `flai/internal/check/check_layout.go`, with its tests in `tests_test.go`. The workflow loader and parser are `flai/internal/workflow/load.go` and `workflow.go`, and the kept workflow file is in `flai/internal/upgrade/upgrade.go`.
    - `flai/internal/workflow/migrate.go` and `migrate_test.go` are new files that T-3452 names.
  - Docs: the documents that describe the two keys are `design/system/project-manifest.md`, `design/system/workflow.md`, `design/system/flai-cli.md`, `docs/operators/settings.md` (the `tests[].queue` and `tests[].when` rows), `docs/users/flai.md`, `docs/users/flai-reference.md`, and the project additions in `design/conventions/tooling.md`. `scripts/close-out.sh` and its template copy name `queue: true`, which brings in `template/CHANGELOG.md`.
  - No folder touch. The new ADR's file name is not known until `flai adr new` gives it, and `flai task done` widens T-3450's touches with it.
- Forecast: 1h30m. flai gave 1h3m, at 110 s per unit of size over 142 large-band feature stories, size 34. It is raised 27m for three reasons:
  - seven tasks across four Go packages;
  - an ADR whose mapping of `when` decides whether criterion 4 can hold;
  - a close-out that runs `integration` and `smoke`, about 12 minutes, since the story touches `flai/` and `template/`.
- The delivery is flai's 09:27Z plus the same 27m.
- Cost of delay: 137.06 USD a week, as `flai cod` gives it after the forecast was written. The story has no inputs of its own. The figure is its share of E-0034's 1500.00 USD a week from the operator's `time_lost_per_cycle` of 10h, by its 1h30m of the 16h25m forecast over the epic's open stories without inputs. It stands unadjusted: no input of the operator's is missing.
