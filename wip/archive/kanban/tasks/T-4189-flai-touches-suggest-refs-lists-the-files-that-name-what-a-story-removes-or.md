---
id: T-4189
type: task
nature: improvement
title: flai touches suggest --refs lists the files that name what a story removes or renames
status: done
parent: S-0988
owner: alex
created: 2026-12-17T08:33:30Z
updated: 2026-12-17T11:11:18Z
transitions:
  - to: ready
    at: 2026-12-17T11:04:26Z
    by: agent-S-0988
  - to: in-progress
    at: 2026-12-17T11:04:26Z
    by: agent-S-0988
  - to: done
    at: 2026-12-17T11:11:18Z
    by: agent-S-0988
stream: S-0988
tags: [flai, planning, cli]
touches: [flai/cmd/touches.go, flai/cmd/touches_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-4188]
usage:
  source: log
  seconds: 412
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 23
      output: 4107
      cache_read: 2504879
      cache_write: 44322
      cost: 0.8891
---
# T-4189 flai touches suggest --refs lists the files that name what a story removes or renames

## Work

In `newTouchesSuggestCmd` (`flai/cmd/touches.go`), add `--refs <word>`, repeatable (a string slice), described as the files that name a key, field, flag, command, type, or function the story removes or renames. Call T-4188's function with the words, and keep its result apart from the co-change list: `touchesSuggestion` gains `refs`, one entry per word with its files, so `--json` says why each file appears. `printTouchesSuggestion` prints, after the co-change list, a header per word naming it and how many files name it, then the files, or a line saying no tracked file names it.

With `--refs` given, a story with no touches and no path is not refused: print the refs alone and say there were no seeds for co-change. Without `--refs`, the refusal stays, and its message names `--refs` as the other way to start. Update the command's `Long` and `Example`.

It waits for T-4188, whose function it calls.

Reproduce I-0469 in `flai/cmd/touches_test.go`, beside `TestTouchesSuggestCountsFilesChangedWithTheSeeds`: a repository whose history changes a key's definition alone, and other files that name the key but never changed with it, as S-0945's callers did. Co-change lists none of them; `--refs <key>` lists every one, in the text and in `--json`, and leaves out a file under `wip/`.

Regenerate `docs/users/flai-reference.md` and `docs/operators/settings.md` with `make flai-reference`.

## Done when

- `flai test flai/cmd/touches.go flai/cmd/touches_test.go` passes, `TestReferenceIsCurrent` and `TestFlagIndexIsCurrent` included.
- The new test fails with `--refs` taken out of the run, and passes with it.
- `scripts/flai.sh touches suggest S-0988 --refs CoChanged`, run in the story's worktree, lists `flai/cmd/touches.go` and `flai/internal/planning/cochange.go`, checked by hand.

## Notes
