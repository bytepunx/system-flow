---
id: T-4148
type: task
nature: improvement
title: The sources the settings index's walk reads select the settings-index tier
status: done
parent: S-0979
owner: alex
created: 2026-12-17T03:30:17Z
updated: 2026-12-17T03:47:49Z
transitions:
  - to: ready
    at: 2026-12-17T03:47:03Z
    by: agent-S-0979
  - to: in-progress
    at: 2026-12-17T03:47:03Z
    by: agent-S-0979
  - to: done
    at: 2026-12-17T03:47:49Z
    by: agent-S-0979
stream: S-0979
tags: [flai, tests]
touches: [system-flow.yaml, flai/internal/verify/select_test.go]
after: [T-4147]
usage:
  source: log
  seconds: 46
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 2154
      cache_read: 516640
      cache_write: 25679
      cost: 0.3519
---
# T-4148 The sources the settings index's walk reads select the settings-index tier

## Work

The `settings-index` tier in `system-flow.yaml` is selected only by `docs/operators/settings.md` and `docs/users/flai-reference.md`. Once T-4147 runs the variable check under `-short`, the `go-test` tier reports a new variable read in a package `flai/cmd` imports, but not one read in `install.sh`, in the flaiover sources the walk reads (`flaiover/src/**/*.ts`, `flaiover/server.js`, `flaiover/scheme.js`, tests and `testing.ts` left out), or in a Go package `cmd` does not import, such as `flai/pilot`.

Add those sources to the tier's `paths`, with `!` patterns for what the walk excludes: Go test files, flaiover's test files, and `testing.ts`. Choose between `flai/**/*.go` and the Go packages `cmd` does not import by what each costs `flai test` on a Go change, and record the choice and its reason in the task's Notes.

Extend `TestRepositoryManifestChecksTheSettingsIndexWhenItChanges` in `flai/internal/verify/select_test.go`, or add a test beside it: a change to `install.sh` alone, and to a flaiover source the walk reads, selects `settings-index`; a flaiover test file alone does not.

It waits for T-4147: before it, the tier skips the very check these paths select it for, so its Done when cannot be checked.

## Done when

- The new selection test fails without the new paths and passes with them.
- `flai test install.sh` runs `settings-index` and fails when a `${NAME:-…}` variable with no row on the page is added to `install.sh`, checked by hand and reverted.
- `flai check --strict` reports nothing on `system-flow.yaml`.

## Notes

- Chose `flai/**/*.go`, less the test files, over a list of the packages `cmd` does not import. The tier takes about 2s on a Go change. A list would go stale with each new package outside `cmd`'s imports.
- Moved the tier ahead of `go-test`. Tiers run in the manifest's order, and T-4147's probe in `flai/internal/guard` was named only after `go-test`'s 10m8.9s. Now `settings-index` names it first, in about 2s.
- Against main's `system-flow.yaml` the new selection test fails on all six sources; with the new paths it passes.
- Probes, each reverted: `flai test install.sh` failed in `settings-index` in 2s, and `flai test flai/pilot/main.go` in 6.9s with `go-test` not reached, both naming the variable. `TestSettingsIndexIsComplete` named one added to `flaiover/server.js`.
