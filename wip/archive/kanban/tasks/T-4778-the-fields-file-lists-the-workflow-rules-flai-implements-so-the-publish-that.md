---
id: T-4778
type: task
nature: improvement
title: The fields file lists the workflow rules flai implements, so the publish that adds one raises flai.minimum
status: done
parent: S-1109
owner: alex
created: 2026-12-30T15:31:59Z
updated: 2026-12-31T10:45:16Z
transitions:
  - to: ready
    at: 2026-12-31T10:37:52Z
    by: agent-S-1109
  - to: in-progress
    at: 2026-12-31T10:37:52Z
    by: agent-S-1109
  - to: done
    at: 2026-12-31T10:45:16Z
    by: agent-S-1109
stream: S-1109
tags: [cli, tests]
touches: [flai/internal/workflow/fields.go, flai/internal/workflow/fields_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/workitem/fields_test.go]
after: [T-4776]
usage:
  source: log
  seconds: 444
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 110
      output: 4210
      cache_read: 759938
      cache_write: 48242
      cost: 0.6226
---
# T-4778 The fields file lists the workflow rules flai implements, so the publish that adds one raises flai.minimum

## Work

Waits for T-4776, whose ADR decides this and gives the number the comments cite.

An older flai that skips a rule should not skip it for good. `release.RaiseMinimum` raises `flai.minimum` to a release whose `front-matter-fields.txt` changed, once the publishing flai is that release or newer. The file lists the workflow file's keys, and not its rule names.

1. Add an entry for the rule names, sorted, to `workflow.Fields()` in `flai/internal/workflow/fields.go`, taken from `RuleNames()`, so that the list is the code's.
2. Write the line into `front-matter-fields.txt` as `TestFieldsFileIsTheCode` prints it, and say in the file's header what it is for.
3. Update the comments that say every listed name is a key flai refuses when it does not know it: a rule is skipped, not refused.

`flai/internal/release` needs no change, since it compares the file whole.

## Done when

- [ ] `TestFieldsAreTheDecodersKeys` expects the new entry and compares it with the vocabulary
- [ ] `TestFieldsFileIsTheCode` passes with the new line, and fails when a rule is added to the vocabulary and not to the file
- [ ] The tests of `./internal/workflow`, `./internal/workitem`, and `./internal/release` pass under `-short`

## Notes
