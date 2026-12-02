---
id: T-3689
type: task
nature: remediation
title: The undone check keeps main's one-line YAML or JSON list that the branch's list on the same key extends
status: done
parent: S-0865
owner: alex
created: 2026-12-02T19:28:55Z
updated: 2026-12-02T20:10:37Z
transitions:
  - to: ready
    at: 2026-12-02T20:01:23Z
    by: system-flow
  - to: in-progress
    at: 2026-12-02T20:01:23Z
    by: system-flow
  - to: done
    at: 2026-12-02T20:10:37Z
    by: agent-S-0865
stream: S-0865
tags: [flai, sync]
touches: [flai/internal/storygit/undone.go, flai/internal/storygit/undone_test.go, flai/internal/storygit/sync_test.go]
after: [T-3688]
usage:
  source: log
  seconds: 554
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 25
      output: 7254
      cache_read: 1815948
      cache_write: 113530
      cost: 1.1897
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 7
          cache_read: 39968
          cache_write: 1011
          cost: 0.0133
---
# T-3689 The undone check keeps main's one-line YAML or JSON list that the branch's list on the same key extends

## Work

Stop the undone check from reading a one-line list the branch extends as main's line undone. It waits for T-3688, whose tests show the record this task removes and whose skips it takes out.

- In `flai/internal/storygit/undone.go`, let `notKept` keep a line of main's in a file whose extension is `.yaml`, `.yml`, or `.json` when the line is a flow sequence on one line, text, then `[`, elements, then `]` and at most a trailing comma, and a line the branch adds has the same text before its `[` and a sequence that holds every element of main's. Compare the elements as a multiset, in any order, each trimmed of white space and of one pair of matching quotes.
- The same text before `[` keeps the key and its indent, so a line commented out, or a list under another key, keeps nothing. Each added line keeps one of main's lines at most. An added line that is one of `mainRemoved` keeps none, so a replayed revert is still caught, as ADR-0297 and ADR-0336 hold for their lines.
- Every other line of a file that is not markdown is undone as the position compare of ADR-0309 found it. Markdown files and issue files keep their rules unchanged.
- Because `RecordedUndone` uses `notKept` too, a path recorded before the rule drops out of the record at the next sync or acceptance. Cover that with a case in `sync_test.go` or `undone_test.go`.
- Remove the `t.Skip` from T-3688's tests.

## Done when

- T-3688's tests pass with no skip: a branch that extends main's one-line list records no undone path, and the cases T-3688 names as undone are still undone.
- `go test ./internal/storygit/` passes.

## Notes
