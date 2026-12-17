---
id: T-4147
type: task
nature: improvement
title: TestSettingsIndexIsComplete checks the environment variables under -short
status: done
parent: S-0979
owner: alex
created: 2026-12-17T03:30:08Z
updated: 2026-12-17T03:46:32Z
transitions:
  - to: ready
    at: 2026-12-17T03:32:32Z
    by: agent-S-0979
  - to: in-progress
    at: 2026-12-17T03:32:32Z
    by: agent-S-0979
  - to: done
    at: 2026-12-17T03:46:32Z
    by: agent-S-0979
stream: S-0979
tags: [flai, tests]
touches: [flai/cmd/settings_doc_test.go]
usage:
  source: log
  seconds: 840
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 13
      output: 6041
      cache_read: 1449255
      cache_write: 72035
      cost: 0.987
---
# T-4147 TestSettingsIndexIsComplete checks the environment variables under -short

## Work

`TestSettingsIndexIsComplete` in `flai/cmd/settings_doc_test.go` skips under `-short`, the flag the `go-test` and `settings-index` tiers pass, so a variable flai newly reads with no row in `docs/operators/settings.md` first fails in the close-out's integration tier (I-0498: S-0978's `CLAUDE_PROJECT_DIR`).

Its cost is the walk: `namesIn` filters files by path but descends into every folder, which under `flaiover/` is about 42,000 files, nearly all in `node_modules`. Make `namesIn` return `fs.SkipDir` for the folders the exclude pattern names (`node_modules`, `.svelte-kit`, `build`, and `.git`), so it no longer enters them, then drop the `testing.Short()` skip. Measure the test's time under `-short` before and after, and write both in the task's Notes; when it still takes more than a second or two, say what costs it before you go on.

Extend `TestSettingsIndexWalks`, or add a test beside it, that reproduces I-0498: a temporary tree whose Go file reads `os.Getenv("NEW_VARIABLE")` and a page section without it, so the check reports the name under `-short`; and a file inside a `node_modules` folder that the walk does not read.

It waits for no task.

## Done when

- `go test -short -run '^TestSettingsIndex' ./cmd` in `flai/` runs `TestSettingsIndexIsComplete` rather than skipping it, and passes.
- The new test fails when the pruning or the check is taken out, and passes with them.
- Adding `os.Getenv("FLAI_UNNAMED_PROBE")` to a file in `flai/internal/guard` makes `flai test` on that file fail in `go-test` naming the variable, checked by hand and reverted.
- The test's time under `-short`, before and after, is in the task's Notes.

## Notes

- Time of `TestSettingsIndexIsComplete`. Before, under `-short`: 0.00s, skipped. The whole walk, without `-short`, in the main checkout with `flaiover/node_modules` installed: 0.53s, 0.55s, and 0.66s. After, pruned and under `-short`, over the same checkout: 0.40s three times. The walk was never slow with a warm file cache, so the pruning saves little here.
- The exclude pattern already named the three folders, so a folder is tested against it with a trailing slash. `.git` is under none of the walked roots, so it is not named.
- `TestSettingsIndexReportsANewVariable` is the new test. With the pruning taken out it fails on the unreadable `node_modules`.
- The probe in `flai/internal/guard` failed `flai test` in `go-test`, naming `FLAI_UNNAMED_PROBE`, after 10m8.9s: nearly every package imports guard, and the tier runs on one core. Reverted.
