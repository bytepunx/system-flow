---
id: T-3625
type: task
nature: improvement
title: storygit merges a Go file's three stages when each side only adds whole top-level declarations at one place
status: done
parent: S-0857
owner: alex
created: 2026-11-27T23:58:11Z
updated: 2026-11-28T23:45:41Z
transitions:
  - to: ready
    at: 2026-11-28T23:35:00Z
    by: agent-S-0857
  - to: in-progress
    at: 2026-11-28T23:35:00Z
    by: agent-S-0857
  - to: done
    at: 2026-11-28T23:45:41Z
    by: agent-S-0857
stream: S-0857
tags: [go, git]
touches: [flai/internal/storygit/gomerge.go, flai/internal/storygit/gomerge_test.go]
after: [T-3623]
usage:
  source: log
  seconds: 641
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 26
      output: 159
      cache_read: 1287074
      cache_write: 74185
      cost: 0.5253
---
# T-3625 storygit merges a Go file's three stages when each side only adds whole top-level declarations at one place

## Work

Add `MergeGo(base, ours, theirs string) (string, error)` in `flai/internal/storygit/gomerge.go`, the rule ADR-0326 decides, with the signature `MergeMarkdown` has so `issues.mergeStopped` can call it. It waits for T-3623 because it builds that rule. It works by top-level declarations, not by `merge3`'s lines (ADR-0326, Alternatives): parse each version with `go/parser` (with comments), cut it into its head (the text before the first declaration that is not an import) and its declarations (doc comment to end), require blank text between and after them, require each side to be base's head and base's declarations in order with their text unchanged plus added declarations, and lay the merge out as the head, then at each place base's declaration, ours' additions, then theirs'. An addition both sides made with the same text at the same place is kept once. Refuse with an error wrapping `ErrNotSettled` when a version does not parse, a side changes the head or a base declaration, the two sides add declarations of one name (functions, methods by receiver type and name, types, vars, consts; `_` and `init` excepted), or the merged file does not parse or `go/format.Source` would change it.

## Done when

- `gomerge_test.go` covers, in table tests: two sides each appending test functions after the same function, the I-0409 case from `flai/internal/verify/select_test.go`, which merges to both functions whole, ours first, gofmt-clean; additions at different places; one identical addition kept once; and the refusals: a side that edits an existing function, a side that adds an import, both sides declaring one name, a version that does not parse, and a comment between declarations.
- `flai test flai/internal/storygit` passes.

## Notes
