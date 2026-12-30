---
id: T-4659
type: task
nature: improvement
title: The moves before the lane name static and behavior alone, and go-test takes the scoped tier's place in the close-out
status: in-progress
parent: S-1085
owner: alex
created: 2026-12-30T03:09:11Z
updated: 2026-12-30T03:55:43Z
transitions:
  - to: ready
    at: 2026-12-30T03:55:43Z
    by: agent-S-1085
  - to: in-progress
    at: 2026-12-30T03:55:43Z
    by: agent-S-1085
stream: S-1085
tags: [cli]
touches: [system-flow.yaml, design/workflows/board.md, flai/internal/verify/select_test.go, flai/cmd/suites_e2e_test.go, flai/internal/serve/statejob_test.go]
---
# T-4659 The moves before the lane name static and behavior alone, and go-test takes the scoped tier's place in the close-out

## Work

It waits for nothing.

`design/workflows/board.md`:

- The story's moves from in-progress to `review` and from `review` to `validate` both give `verify: {suites: [static, behavior], severity: warn}`. A close-out runs the suites of the moves out of the state its story is in, so both must change.
- The lane's `runs` and the acceptance's `verify`, with its `all` and `when`, stay as they are.
- Rewrite the prose and the table: what the close-out runs, that a real-git test first runs in the lane, and which gates the lane's suites still carry.

`system-flow.yaml`:

- `integration-changed` stays, in its suite of its own, so that `flai test --suite integration-changed <paths>` still runs a package's real-git tests between tasks. No move names it, so no close-out selects it, and `go-test` runs with nothing to cover it.
- `go-test` selects `flai/**`, as `integration-changed` does, in place of the Go files and `testdata`. A file a package embeds, such as `flai/internal/workflow/baseline/board.md`, then still runs that package's tests and its importers' in the close-out.
- `go-test` moves to just before `flaiover` and gains `parallel: true`, as `integration-changed` has it. Left where it is and unmarked, it would run before `flaiover` and not beside it, and a story that changes both `flai/` and `flaiover/` would close out no sooner than today. `settings-index` stays before it. Leave this bullet out if the operator says so on the plan's thread.

Tests, on this repository's own manifest and board:

- `TestRepositoryRunsIntegrationAndSmokeWholeInTheLaneAlone`: the close-out in both states runs `go-test` for the changed packages and their importers, and neither `integration-changed`, `integration`, nor `smoke`. The lane's part stays.
- `repositoryCloseOutSuites` and the `TestRepositoryCloseOut` tests: the new suites, `go-test passed` in place of the scoped tier, and a failing `go-test` that stops the close-out in place of a failing `integration-changed`.
- A new case for a real-git test the story breaks: with the `integration` tier a stub that prints a failing test as `go test -json` does, the close-out passes, and `flai verify <story> --suite integration --all`, which the lane's job runs, fails and names the test.
- `TestAStateJobWhoseSuiteFailsSendsTheStoryBack`: the send-back's thread quotes the failing test's name for the `integration` suite too.

## Done when

- For a change to `flai/`, to an embedded file under `flai/`, to `template/`, to `scripts/integration.sh`, and to documents alone, the tests show which tiers the close-out in progress, the close-out in review, and the lane each run.
- The failure cases are covered: a failing `go-test` stops the close-out, which names it; a failing `integration` in the lane sends the story back with the test named; and an acceptance by hand from the lane is still refused until its suites passed, by the tests of S-1078 unchanged.
- A story closed out by the two suites is still eligible for the lane, by `TestAStoryClosedOutByTheRepositorysSuitesIsEligibleForTheLane`.
- `flai test --suite integration-changed flai/internal/taskdone` still runs that package's real-git tests.
- `flai check --strict` passes with both files, and `flai test` passes on the changed paths.

## Notes

A story whose branch changes `design/workflows/board.md` is approved by the operator alone (ADR-0394).
