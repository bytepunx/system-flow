---
id: T-4950
type: task
nature: remediation
title: Two test tiers run the operator-text guards when a file they read changes, with tests that reproduce I-0555
status: done
parent: S-1144
owner: alex
created: 2027-01-01T15:24:42Z
updated: 2027-01-02T01:02:01Z
transitions:
  - to: ready
    at: 2027-01-01T16:52:32Z
    by: agent-S-1144
  - to: in-progress
    at: 2027-01-01T16:52:32Z
    by: agent-S-1144
  - to: done
    at: 2027-01-02T01:02:01Z
    by: agent-S-1144
stream: S-1144
tags: [flai, flaiover, tests]
touches: [system-flow.yaml, flai/internal/verify/select_test.go, flai/internal/verify/newcommits_test.go, flai/cmd/suites_e2e_test.go]
usage:
  source: log
  seconds: 1174
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1029
      output: 22106
      cache_read: 3282715
      cache_write: 349422
      cost: 3.8104
    - model: claude-sonnet-5-6
      input: 19
      output: 9691
      cache_read: 330730
      cache_write: 126597
      cost: 0.4465
---
# T-4950 Two test tiers run the operator-text guards when a file they read changes, with tests that reproduce I-0555

## Work

Waits for no task.

The two guards read files from disk and import none of them. `go-test` runs only the changed packages, and the `vitest` tier only the tests related to the changed files. So a change to a file a guard reads does not select the guard. S-1139 added `flai/cmd/preference.go`, passed its close-outs, and was sent back by the validating lane (TH-1848).

1. Write the failing tests first, beside the other tests of this repository's manifest in `flai/internal/verify/select_test.go`. They read `system-flow.yaml` and are not gated under `-short`.
2. Add a tier `operator-text` to `tests` in `system-flow.yaml`, just after `settings-index` and shaped like it:
   - command, as an argument list: `env GOMAXPROCS=2 go test -json -p 1 -short -count=1 -timeout 5m -run ^TestOperatorText ./internal/serve`
   - `dir: flai`, `format: go-test-json`, `suite: behavior`
   - paths, the files the guard reads: `flai/cmd/*.go`, `flai/internal/serve/*.go`, and `flai/internal/hostapi/*.go`, without `flai/**/*_test.go`; `docs/operators/index.md`; `docs/users/flai-reference.md`
3. Add a tier `no-host-commands`, just after `design-routes` and shaped like it:
   - command, as an argument list: `../scripts/flaiover-unit.sh run --reporter=json src/lib/no-host-commands.test.ts`
   - `dir: flaiover`, `format: vitest-json`, `suite: behavior`
   - paths, the files the guard reads: `flaiover/src/**/*.svelte` and `flaiover/src/**/*.ts`, without `*.test.ts`, `*.fixture.ts`, and `flaiover/src/lib/server/testing.ts`; `docs/operators/index.md`; `docs/users/flai-reference.md`
4. Add `operator-text` to the `covers` of `integration`, and `no-host-commands` to the `covers` of `flaiover`. Each runs the same test.
5. Update the tests that list this repository's tiers. `TestRepositoryManifestLintsChangedFlaioverFiles` lists those of a changed page. Add `docs/operators/index.md` as a commit to `TestThisRepositorysDocumentsRunNeitherFlaioverNorGoTest`, and add it and a file under `flai/cmd/` to `TestRepositoryCloseOutRunsTheShortGoTestsAndNoIntegrationTier`.

Leave both guards, their rules, and their lists as they are.

## Done when

- [ ] A test shows that the close-out's suites, in progress and in review, select `operator-text` with that command, and before `go-test` where both run, for a file in each of `flai/cmd`, `flai/internal/serve`, and `flai/internal/hostapi`, and for each of the two documents; it fails without the tier
- [ ] A test shows that `flai test` selects `no-host-commands` with that command for a `.svelte` page, for a `.ts` source, and for each of the two documents; it fails without the tier
- [ ] A test shows that a close-out of `docs/operators/index.md` alone runs both tiers, and neither `go-test` nor the whole `flaiover` tier
- [ ] A test shows that files the guards pass over select neither tier: a `_test.go` file, a `.test.ts` file, and another document
- [ ] A test fails when the `-run` of `operator-text` does not match `TestOperatorTextNamesNoCommandWithoutActionOrShellRow` in `flai/internal/serve/operator_text_test.go`, since `go test` passes when `-run` matches nothing
- [ ] A test shows that a failing `operator-text` stops `flai verify` there, with a finding that names the failed test and `go-test` not reached
- [ ] A test shows that under `--all` `integration` covers `operator-text` and `flaiover` covers `no-host-commands`
- [ ] Both tiers pass on this tree, and the tests of `./internal/verify` and `./cmd` pass under `-short`

## Notes
