---
id: T-4784
type: task
nature: improvement
title: flai stream sync names each file it took a doubled import out of, in its report and its JSON
status: done
parent: S-1111
owner: alex
created: 2026-12-30T15:40:47Z
updated: 2027-01-01T19:55:18Z
transitions:
  - to: ready
    at: 2027-01-01T19:49:07Z
    by: agent-S-1111
  - to: in-progress
    at: 2027-01-01T19:49:07Z
    by: agent-S-1111
  - to: done
    at: 2027-01-01T19:55:18Z
    by: agent-S-1111
stream: S-1111
tags: [cli, git]
touches: [flai/cmd/stream.go, flai/cmd/stream_sync.go, flai/cmd/stream_sync_test.go, docs/users/flai-reference.md]
after: [T-4783]
usage:
  source: log
  seconds: 371
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 700
      output: 3799
      cache_read: 375637
      cache_write: 23885
      cost: 0.345
---
# T-4784 flai stream sync names each file it took a doubled import out of, in its report and its JSON

## Work

Waits for T-4783, whose result field it reports.

1. In `flai/cmd/stream_sync.go`, print one line per file in `printSyncChecksOn`, beside the changelogs' line, saying that the import both sides added was taken out once and committed, with the ADR's number. `flai task done` prints its sync through the same function.
2. In `flai/cmd/stream.go`, add the key `imports` to the JSON of a finished sync. That map is built by hand, so the result's own field does not reach it (D-0592). A stopped sync does not carry the key, as it carries no `changelogs`.
3. Describe the step in the command's long help, and write `docs/users/flai-reference.md` again with `make flai-reference`.

## Done when

- [ ] A test of `flai stream sync` on two stories that added one import to a file shows the report naming the file, and `imports` listing it under `--json`
- [ ] A test shows a sync with nothing doubled prints no such line and gives `imports` as an empty list, not null
- [ ] A test shows a sync stopped on a conflict gives no `imports`
- [ ] `TestReferenceIsCurrent` passes, and so do the tests of `./cmd` that run the sync

## Notes
