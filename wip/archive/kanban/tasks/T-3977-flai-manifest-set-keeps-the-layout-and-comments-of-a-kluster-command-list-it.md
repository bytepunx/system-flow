---
id: T-3977
type: task
nature: remediation
title: flai manifest set keeps the layout and comments of a kluster command list it writes again
status: done
parent: S-0939
owner: alex
created: 2026-12-11T05:22:45Z
updated: 2026-12-11T08:28:05Z
transitions:
  - to: ready
    at: 2026-12-11T08:07:11Z
    by: system-flow
  - to: in-progress
    at: 2026-12-11T08:07:11Z
    by: system-flow
  - to: done
    at: 2026-12-11T08:28:05Z
    by: agent-S-0939
stream: S-0939
tags: [flai]
touches: [flai/internal/manifest/settings.go, flai/internal/manifest/settings_test.go, flai/cmd/components_test.go, flai/internal/manifest/settings_list.go]
after: [T-3976]
usage:
  source: log
  seconds: 1254
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 18
      output: 67
      cache_read: 2530805
      cache_write: 30176
      cost: 1.0192
---
# T-3977 flai manifest set keeps the layout and comments of a kluster command list it writes again

## Work

The `KindCommand` render in `Setting.parse` (`flai/internal/manifest/settings.go`) writes `kluster.build`, `kluster.deploy`, and `kluster.teardown` as one flow list, so a command laid out as a block list over several lines comes back on one line, without the comments inside it (I-0465).

- A command whose arguments read back as they were keeps its lines, as `oldField.written` keeps an unchanged field's.
- A changed command keeps the layout it had: a block list stays one argument a line at its indent, and a flow list stays on one line. The comment after an argument stays with it while the argument is still in the list. The comments of an argument gone from it go above the key, as `oldField.written` moves the comments inside a changed value.
- Tests in `flai/internal/manifest/settings_test.go`: the same command over several lines with comments is left as it was; a changed argument keeps the block layout and the other arguments' comments; a flow list stays a flow list with its line's comment.

It waits for T-3976, which changes `settings.go` and `settings_test.go` too and adds the merge helpers this reuses.

## Done when

- [ ] Setting a kluster command to the value it has leaves `system-flow.yaml` byte for byte as it was
- [ ] A changed command keeps its block or flow layout and the comments of the arguments still in it, each case covered by a test
- [ ] `flai test` on the changed paths passes

## Notes
