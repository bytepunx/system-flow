---
id: T-3951
type: task
nature: remediation
title: flai manifest set tests keeps the comments inside the tests block, with a test of each case
status: done
parent: S-0931
owner: alex
created: 2026-12-11T02:51:22Z
updated: 2026-12-11T03:09:03Z
transitions:
  - to: ready
    at: 2026-12-11T02:55:09Z
    by: agent-S-0931
  - to: in-progress
    at: 2026-12-11T02:55:09Z
    by: agent-S-0931
  - to: done
    at: 2026-12-11T03:09:03Z
    by: agent-S-0931
stream: S-0931
tags: [flai]
touches: [flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/internal/manifest/settings_list.go]
usage:
  source: log
  seconds: 834
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 9
      output: 7112
      cache_read: 1121446
      cache_write: 55136
      cost: 0.8077
---
# T-3951 flai manifest set tests keeps the comments inside the tests block, with a test of each case

## Work

Write the tests first, in `flai/internal/manifest/settings_test.go`, one per case of criteria 1 to 3, on a manifest whose `tests` block holds a comment after a value, a comment on a line of its own inside a tier, and a comment on a line of its own between tiers:

- the same tiers set again keep every comment (criterion 1); run it on the code as it is and see it fail;
- a changed field, an added tier, reordered tiers, and a removed tier keep each remaining tier's comments with that tier, and drop only the removed tier's (criterion 2);
- a changed field keeps the comment on its line, and the manifest reads back as the value given (criterion 3).

Then fix it in `flai/internal/manifest/settings.go`. Give a write's `render` the lines of the block it replaces, `lines[sp.at:sp.end]` in `setKey`, in place of the key's line alone, and change every `render` to take them. In `testsLines`, read the old block's comments by tier name and field: a comment after a field's value stays on that field's line, a comment on a line of its own stays before the field or the end of the tier it sat in, and a comment between tiers goes with the tier below it. Write each kept comment at the new indent. Keep the comment on the `tests:` line as today, and `TestEditSettingsWritesTests` passing.

Write down in this task's Notes where a comment between tiers goes, so that the docs task can say it.

## Done when

- The new tests pass, and the criterion 1 test failed before the fix.
- `flai test` on `flai/internal/manifest/settings.go` and `flai/internal/manifest/settings_test.go` passes.

## Notes

The fix reads the old block in a new file, `flai/internal/manifest/settings_list.go`. Where each comment goes:

- Between tiers, a comment at the dash's indent or less goes with the tier below; one indented past the dash, such as a commented-out field, stays at the end of the tier above, the last tier's included.
- Above the first tier, a comment goes with that tier, unless a blank line parts them: then it heads the list and stays at its top, whatever tiers are removed.
- A field whose value does not change keeps its lines, so its comments and quotes stay as they were. A changed field keeps the comment on its first line; those inside a value over several lines go above it.
- A removed field's comments stay in the tier. A removed tier's go with it, and a renamed tier counts as removed.

`TestEditSettingsKeepsTheCommentsOfTests` failed in every case on the code before the fix, the same tiers set again included.
