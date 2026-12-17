---
id: T-4167
type: task
nature: improvement
title: The manifest design and flai test's guide say a failing Go test gives a finding per failure
status: done
parent: S-0989
owner: alex
created: 2026-12-17T08:31:18Z
updated: 2026-12-17T08:52:04Z
transitions:
  - to: ready
    at: 2026-12-17T08:51:49Z
    by: agent-S-0989
  - to: in-progress
    at: 2026-12-17T08:51:49Z
    by: agent-S-0989
  - to: done
    at: 2026-12-17T08:52:04Z
    by: agent-S-0989
stream: S-0989
tags: [flai, docs]
touches: [design/system/project-manifest.md, docs/users/flai.md]
after: [T-4161]
usage:
  source: log
  seconds: 15
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 4
      output: 627
      cache_read: 414951
      cache_write: 10496
      cost: 0.1795
---
# T-4167 The manifest design and flai test's guide say a failing Go test gives a finding per failure

## Work

Say what T-4161 settled, in the same story, as `documentation.md` asks when behaviour changes.

- `design/system/project-manifest.md`, the `format` bullet under `tests`: add a sentence to what it says of `go-test-json` that a failing test gives a finding for each failure it printed, each with its file, line, and the lines indented under it, so a table test with several wrong rows names them all in one run within `--max` (S-0989, I-0497).
- `docs/users/flai.md` § `flai test`, the paragraph that begins "The answer is never a tier's whole log": say that a failing Go test gives a finding for each failure it printed, and that `--max` and the last line's count of those left out cover them.

Change no other sentence of either section. The help text in `flai/cmd/test.go` and `flai/cmd/verify.go` speaks of findings, not of a test's first failure, so neither changes, and `docs/users/flai-reference.md` stays current.

It waits for T-4161, whose behaviour it describes.

## Done when

- Both documents say a failing Go test gives a finding per failure, in the present tense, with no forward reference.
- `flai test design/system/project-manifest.md docs/users/flai.md` passes the markdown lint.

## Notes
