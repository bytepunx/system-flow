---
id: T-3857
type: task
nature: remediation
title: docedit's atomic write goes through atomicfile, which syncs the file and its folder before and after the rename
status: done
parent: S-0902
owner: alex
created: 2026-12-09T05:06:47Z
updated: 2026-12-10T02:57:20Z
transitions:
  - to: ready
    at: 2026-12-10T02:18:29Z
    by: system-flow
  - to: in-progress
    at: 2026-12-10T02:18:29Z
    by: system-flow
  - to: done
    at: 2026-12-10T02:57:20Z
    by: agent-S-0902
stream: S-0902
tags: [flai, durability]
touches: [flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go, flai/internal/atomicfile/atomicfile.go, flai/internal/atomicfile/atomicfile_test.go]
usage:
  source: log
  seconds: 2331
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 18
      output: 5528
      cache_read: 1130159
      cache_write: 68484
      cost: 0.7276
---
# T-3857 docedit's atomic write goes through atomicfile, which syncs the file and its folder before and after the rename

## Work

`writeAtomic` in `flai/internal/docedit/docedit.go` (511-539) writes a `.flai-save-*` temporary file, closes it, and renames it over the document with no `Sync` on the file or its folder, so a crash after the rename can leave an empty design document (I-0137 fixed the same in `atomicfile`). `flai/internal/atomicfile/atomicfile.go` (20-53) syncs the temporary file before the rename and the folder after it. Its callers are `Save` (`docedit.go:293`), the restores at 298 and 305, and `file.go:186`, `:204`, and `:300`.

Make `writeAtomic` keep what it does now, refusing a file that does not exist and keeping the file's mode, and write through `atomicfile.WriteFile` with that mode, so that docedit's temporary files take atomicfile's one name pattern, `.<base>.*.tmp`. Add to `atomicfile` only what docedit needs and it lacks, if anything.

Waits for no other task: it changes only `docedit` and `atomicfile`.

## Done when

- [ ] `writeAtomic` writes through `atomicfile.WriteFile`, so the temporary file is synced before the rename and the folder after it, and no `.flai-save-*` file is written any more.
- [ ] A test in `flai/internal/docedit/docedit_test.go` shows a save keeps the file's mode, refuses a missing file, and leaves no temporary file behind.
- [ ] `scripts/flai-test.sh` passes for `flai/internal/docedit` and `flai/internal/atomicfile`.

## Notes
