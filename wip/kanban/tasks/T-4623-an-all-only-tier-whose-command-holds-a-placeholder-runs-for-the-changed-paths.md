---
id: T-4623
type: task
nature: improvement
title: An all_only tier whose command holds a placeholder runs for the changed paths in a close-out, and in flai test when its suite is named
status: done
parent: S-1078
owner: alex
created: 2026-12-29T17:29:45Z
updated: 2026-12-29T19:24:23Z
transitions:
  - to: ready
    at: 2026-12-29T18:59:05Z
    by: agent-S-1078
  - to: in-progress
    at: 2026-12-29T18:59:05Z
    by: agent-S-1078
  - to: done
    at: 2026-12-29T19:24:23Z
    by: agent-S-1078
stream: S-1078
tags: [cli]
touches: [flai/internal/verify/select.go, flai/internal/verify/select_test.go, flai/internal/manifest/manifest_tests.go, flai/internal/mcpserver/test.go, flai/internal/mcpserver/test_test.go, flai/cmd/test.go, flai/cmd/test_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/system/project-manifest.md, flai/internal/verify/run_test.go, flai/internal/verify/story_test.go, flai/internal/verify/verify.go]
usage:
  source: log
  seconds: 1518
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 84
      output: 3224
      cache_read: 824618
      cache_write: 21580
      cost: 0.4024
---
# T-4623 An all_only tier whose command holds a placeholder runs for the changed paths in a close-out, and in flai test when its suite is named

## Work

It waits for nothing. Today `selectStoryTiers` in `flai/internal/verify/select.go` gives every `all_only` tier the arguments it has under `--all`, so `{importers}` becomes `./...`, and `flai test` with paths never selects one. A scoped integration tier can therefore not be written in the manifest alone: without `all_only` it would run in every `flai test`.

- In a story's selection, an `all_only` tier whose `command` holds `{packages}`, `{files}`, or `{importers}` is selected by its paths, with its placeholders filled from them, and left out when a placeholder comes to nothing. One with no placeholder runs whole, as now.
- `flai test --suite <suite> <paths>`, and the MCP tool `test` with `suite` and `paths`, select such a tier too, since the suite is named. `flai test <paths>` with no suite leaves it out, as now. `--all`, `--at`, and a tier's name still run it whole.
- Add no key to the manifest: the installed flai reads this repository's manifest and refuses a key it does not know.
- `StaleTiersOf` and `sentBack` read the same selection, so main's paths send the tier back only when they select it. Cover that with a test.
- Update the help of `flai test`, the MCP tool's description, `flai-reference.md` with `make flai-reference`, the section on running the tests for what changed in `docs/users/flai.md`, the `tests[].all_only` row of the settings index, and the `all_only` items of `project-manifest.md`.

## Done when

- Tests show the tier selected with the changed packages in a story's selection and under a named suite with paths, and whole under `--all`.
- Tests show it left out of `flai test <paths>`, and of a story whose paths hold no Go package.
- An `all_only` tier with no placeholder selects as before in each of those runs.
- `flai test` on the changed paths passes.

## Notes
