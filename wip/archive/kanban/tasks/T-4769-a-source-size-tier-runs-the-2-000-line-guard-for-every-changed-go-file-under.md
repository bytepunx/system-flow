---
id: T-4769
type: task
nature: improvement
title: A source-size tier runs the 2,000-line guard for every changed Go file under flai/, with tests that reproduce I-0598
status: done
parent: S-1106
owner: alex
created: 2026-12-30T15:20:43Z
updated: 2026-12-31T06:26:40Z
transitions:
  - to: ready
    at: 2026-12-31T06:24:08Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T06:24:08Z
    by: system-flow
  - to: done
    at: 2026-12-31T06:26:40Z
    by: agent-S-1106
stream: S-1106
tags: [cli, tests]
touches: [system-flow.yaml, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go]
usage:
  source: log
  seconds: 152
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 510
      output: 9079
      cache_read: 1832495
      cache_write: 147776
      cost: 1.7323
    - model: claude-sonnet-5-6
      input: 17
      output: 8227
      cache_read: 351456
      cache_write: 118489
      cost: 0.4137
---
# T-4769 A source-size tier runs the 2,000-line guard for every changed Go file under flai/, with tests that reproduce I-0598

## Work

Waits for no task. Build it only once the solution is confirmed on the plan's thread.

`TestNoSourceFileIsOver2000Lines` in `flai/internal/check/sourcesize_test.go` reads every Go file under `flai/`, but `go-test` runs only the changed packages. A change to `flai/internal/verify/story.go` therefore never runs it before the validating lane.

1. Write the failing tests first, beside the other `TestRepositoryManifest` tests in `flai/internal/verify/select_test.go`. They read this repository's own `system-flow.yaml` and are not gated under `-short`.
2. Add a tier `source-size` to `tests` in `system-flow.yaml`, just before `settings-index`, shaped like it:
   - command: `env GOMAXPROCS=2 go test -json -p 1 -short -count=1 -timeout 5m -run ^TestNoSourceFileIsOver2000Lines$ ./internal/check`, as an argument list
   - `dir: flai`, `format: go-test-json`, `suite: static`
   - paths: `flai/**/*.go`, without `flai/**/*_test.go` and `flai/**/testdata/**`, the files the guard passes over
3. Add `source-size` to the `covers` of the `integration` tier, which runs the same test.
4. Update the two tests that list this repository's tiers for a Go change: `TestThisRepositorysDocumentsRunNeitherFlaioverNorGoTest` in `newcommits_test.go`, where the tier is reused after a commit of documents alone, and `TestRepositoryCloseOutRunsTheShortGoTestsAndNoIntegrationTier` in `suites_e2e_test.go`.

Leave the guard and its limit as they are.

## Done when

- [ ] A test shows the close-out's suites, in progress and in review, select `source-size` with that command for `flai/internal/verify/story.go`, the file of I-0598, and run it before `go-test`; it fails without the tier
- [ ] A test shows a `_test.go` file, a file under `testdata`, and a document do not select the tier
- [ ] A test fails when the tier's `-run` names no test in `flai/internal/check/sourcesize_test.go`, since `go test` passes when `-run` matches nothing
- [ ] A test shows a failing `source-size` stops `flai verify` there, with a finding that names the failed test and `go-test` not reached
- [ ] A test shows `integration` covers the tier under `--all`
- [ ] The tests of `./internal/verify`, `./internal/check`, and `./cmd` pass under `-short`

## Notes
