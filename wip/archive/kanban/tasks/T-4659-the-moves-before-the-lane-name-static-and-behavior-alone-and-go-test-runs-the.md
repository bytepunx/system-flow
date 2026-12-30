---
id: T-4659
type: task
nature: improvement
title: The moves before the lane name static and behavior alone, and go-test runs the changed packages alone, on two cores, in the scoped tier's place
status: done
parent: S-1085
owner: alex
created: 2026-12-30T03:09:11Z
updated: 2026-12-30T04:56:21Z
transitions:
  - to: ready
    at: 2026-12-30T03:55:43Z
    by: agent-S-1085
  - to: in-progress
    at: 2026-12-30T03:55:43Z
    by: agent-S-1085
  - to: done
    at: 2026-12-30T04:56:21Z
    by: agent-S-1085
stream: S-1085
tags: [cli]
touches: [system-flow.yaml, design/workflows/board.md, flai/internal/verify/select_test.go, flai/cmd/suites_e2e_test.go, flai/internal/serve/statejob_test.go, design/adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md, scripts/test.sh]
usage:
  source: log
  seconds: 3638
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 486
      output: 21535
      cache_read: 3254535
      cache_write: 161511
      cost: 2.3722
    - model: claude-sonnet-5-6
      input: 28
      output: 19792
      cache_read: 1319247
      cache_write: 189930
      cost: 0.8047
---
# T-4659 The moves before the lane name static and behavior alone, and go-test runs the changed packages alone, on two cores, in the scoped tier's place

## Work

It waits for nothing.

`design/workflows/board.md`:

- The story's moves from in-progress to `review` and from `review` to `validate` both give `verify: {suites: [static, behavior], severity: warn}`. A close-out runs the suites of the moves out of the state its story is in, so both must change.
- The lane's `runs` and the acceptance's `verify`, with its `all` and `when`, stay as they are.
- Rewrite the prose and the table: what the close-out runs, that an importing package's test and a real-git test first fail in the lane, and which gates the lane's suites still carry.

`system-flow.yaml`:

- `go-test` runs `{packages}`, the changed packages, in place of `{importers}`. One tier serves the close-out and `flai test` between tasks, as the story's Notes say.
- `go-test` is limited to two cores by a `-p` and a `GOMAXPROCS` that a measured run shows keep the mean at or under two, with its timeout for a package set from that run.
- `go-test` selects `flai/**`, so that a file a package embeds, such as `flai/internal/workflow/baseline/board.md`, still runs that package's tests.
- `go-test` moves to just before `flaiover` and gains `parallel: true`. Unmarked and in its old place, it would run before `flaiover` and not beside it. `settings-index` stays before it.
- `integration-changed` stays, in its suite of its own, for `flai test --suite integration-changed <paths>`. No move names it, so no close-out selects it. `vet` keeps `{importers}`.

Tests, on this repository's own manifest and board:

- `TestRepositoryRunsIntegrationAndSmokeWholeInTheLaneAlone`: the close-out in both states runs `go-test` for the changed packages and for no importer, and neither `integration-changed`, `integration`, nor `smoke`.
- `TestRepositoryManifestRunsChangedGoPackagesShortAndIntegrationWhole`: the command, its two cores, and its timeout.
- `repositoryCloseOutSuites` and the `TestRepositoryCloseOut` tests: the new suites, and a failing `go-test` that stops the close-out.
- Two cases that pass the close-out and fail the lane's `integration` suite, which names the test: a test broken in a package that only imports a changed one, and a real-git test broken in a changed one.
- `TestAStateJobWhoseSuiteFailsSendsTheStoryBack`: the send-back's thread quotes the failing test's name for the `integration` suite too.

## Done when

- For a change to `flai/`, to an embedded file under `flai/`, to `template/`, to `scripts/integration.sh`, and to documents alone, the tests show which tiers the close-out in progress, the close-out in review, and the lane each run.
- The failure cases are covered: a failing `go-test` stops the close-out, which names it; a failing `integration` in the lane sends the story back with the test named; and an acceptance by hand from the lane is still refused until its suites passed, by the tests of S-1078 unchanged.
- A story closed out by the two suites is still eligible for the lane, by `TestAStoryClosedOutByTheRepositorysSuitesIsEligibleForTheLane`.
- `flai test --suite integration-changed flai/internal/taskdone` still runs that package's real-git tests.
- `flai check --strict` passes with both files, and `flai test` passes on the changed paths.

## Notes

A story whose branch changes `design/workflows/board.md` is approved by the operator alone (ADR-0394).

Revised by agent-S-1085 on 2026-12-30 to the operator's second and third decisions (TH-1744).
