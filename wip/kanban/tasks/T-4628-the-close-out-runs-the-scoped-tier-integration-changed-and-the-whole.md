---
id: T-4628
type: task
nature: improvement
title: The close-out runs the scoped tier integration-changed, and the whole integration and smoke suites leave every move before the lane
status: done
parent: S-1078
owner: alex
created: 2026-12-29T17:30:13Z
updated: 2026-12-29T20:01:57Z
transitions:
  - to: ready
    at: 2026-12-29T19:42:30Z
    by: agent-S-1078
  - to: in-progress
    at: 2026-12-29T19:42:30Z
    by: agent-S-1078
  - to: done
    at: 2026-12-29T20:01:07Z
    by: agent-S-1078
stream: S-1078
tags: [cli]
touches: [system-flow.yaml, design/workflows/board.md, flai/internal/verify/select_test.go, flai/cmd/suites_e2e_test.go, design/adrs/0409-this-repository-runs-its-whole-integration-and-smoke-suites-in-the-validating.md]
after: [T-4622, T-4623, T-4627]
usage:
  source: log
  seconds: 1117
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 242
      output: 9260
      cache_read: 2368203
      cache_write: 61974
      cost: 1.1556
---
# T-4628 The close-out runs the scoped tier integration-changed, and the whole integration and smoke suites leave every move before the lane

## Work

It waits for the script's `--packages` run, which its tier calls, for the selection of an `all_only` tier with a placeholder, and for the acceptance's gate, which must stand before the close-out stops running the two suites.

`system-flow.yaml`:

- Add the tier `integration-changed` after `go-test`: dir `flai`, command `../scripts/integration.sh --packages -json {importers}`, the paths of `go-test`, format `go-test-json`, `all_only: true`, `parallel: true`, a suite of its own, and `covers: [go-test]`. If the operator chose the changed packages alone on the plan's thread, it takes `{packages}` and covers nothing, so that `go-test` still runs the importers' short tests.
- Add `integration-changed` to what `integration` covers, so that `flai test --all`, `--at ci`, and `--at batch` do not run it beside the whole suite.
- It gives `settings-index` no cover: that tier is cheap and selects paths outside `flai/` too.

`design/workflows/board.md`:

- The move to review gives `verify: {suites: [static, behavior, integration-changed], severity: warn}`, with no `when`, which the parser refuses for a suite the list does not name.
- The story's move from review to `validate` gives the same `verify`. Without it no move out of review names a suite, and every close-out asked for in review, such as Rebase and resolve, runs every suite.
- The acceptance keeps `suites: all` and its `when`, and the lane's `runs` stays as it is.
- Rewrite the prose for what each step now runs, what `verify` on the move into the lane is for, and why the acceptance gives `all`.

Tests: rewrite those that hold the old shape, `TestRepositoryManifestRunsIntegrationAndSmokeForATemplateOnlyChange`, `TestRepositoryBoardRunsIntegrationAndSmokeAsTheirKeysDid`, and `TestRepositoryBoardWithTheLaneLeavesNoTierToABatch`, and extend `TestTheHostsGoTestsRunWithNoGitIdentity` to the new tier.

## Done when

- Tests on this repository's own manifest and board show, for a change to `flai/`, to `template/`, to `scripts/integration.sh`, and to documents alone, which tiers the close-out in progress, the close-out in review, and the lane each run: neither `integration` nor `smoke` before the lane, and nothing new for a story that changes neither `flai/` nor `template/`.
- A test shows a failing `integration-changed` stops the close-out, named as the step it stopped at.
- A test shows a story in review whose last close-out ran only the named suites is eligible for the lane.
- `flai check --strict` passes with both files and names no suite that no step runs.
- `flai test` on the changed paths passes.

## Notes

A story whose branch changes `design/workflows/board.md` is approved by the operator alone (ADR-0394).
