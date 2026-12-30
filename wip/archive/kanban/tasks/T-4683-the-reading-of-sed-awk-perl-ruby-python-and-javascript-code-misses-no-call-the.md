---
id: T-4683
type: task
nature: remediation
title: The reading of sed, awk, Perl, Ruby, Python, and JavaScript code misses no call the review of S-1087 found
status: done
parent: S-1087
owner: alex
created: 2026-12-30T07:19:51Z
updated: 2026-12-30T07:32:18Z
transitions:
  - to: ready
    at: 2026-12-30T07:19:53Z
    by: agent-S-1087
  - to: in-progress
    at: 2026-12-30T07:19:53Z
    by: agent-S-1087
  - to: done
    at: 2026-12-30T07:32:18Z
    by: agent-S-1087
stream: S-1087
tags: []
touches: [flai/internal/guard/code.go, flai/internal/guard/code_languages.go, flai/internal/guard/awk.go, flai/internal/guard/sed.go, flai/internal/guard/code_test.go, flai/internal/guard/writers_test.go, flai/cmd/guard.go, docs/users/flai-reference.md, design/system/strategic-agents.md]
usage:
  source: log
  seconds: 745
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 228
      output: 14812
      cache_read: 1200470
      cache_write: 52347
      cost: 0.956
---
# T-4683 The reading of sed, awk, Perl, Ruby, Python, and JavaScript code misses no call the review of S-1087 found

## Work

The verifier's review of S-1087 found writes and commands the guard's reading of code missed, and a crash. Fix each and test it:

- `sedWrites` panics on a script that ends in a backslash, and reads a `/` after a class such as `[:space:]` as the delimiter
- Perl's and Ruby's calls without parentheses given a bare word, `unlink shift`, `File.delete ARGV[0]`, `system cmd`, `eval <STDIN>`; Perl's `open` with a lowercase handle; a call after `{`, `&&`, or `::`
- Python's `Path("x").open(m)`, `Path.open(Path("x"), "w")`, and `Path("x").replace("y")`
- awk's `/` after `++` and `--`
- A function of Node's `fs` kept under another name

## Done when

- Each line above is refused, or read as what it is, in the tables of `code_test.go` and `writers_test.go`
- Code cut off anywhere is read without a panic, in every language and in `sed`'s scripts
- The help and `strategic-agents.md` name `/dev/shm` and all of ADR-0414 § 8

## Notes

Past role lines that hold such code, 1,151 of 5,693, were judged again: no panic, and none newly refused wrongly.
