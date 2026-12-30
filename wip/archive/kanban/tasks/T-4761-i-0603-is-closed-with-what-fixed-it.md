---
id: T-4761
type: task
nature: remediation
title: I-0603 is closed with what fixed it
status: done
parent: S-1103
owner: alex
created: 2026-12-30T15:09:14Z
updated: 2026-12-30T16:11:39Z
transitions:
  - to: ready
    at: 2026-12-30T16:10:49Z
    by: agent-S-1103
  - to: in-progress
    at: 2026-12-30T16:10:50Z
    by: agent-S-1103
  - to: done
    at: 2026-12-30T16:11:39Z
    by: agent-S-1103
stream: S-1103
tags: [cli]
touches: [design/issues/I-0603-flai-s-markdown-lint-reads-a-root-markdownlint-cli2-yaml-with-no-config-key-in.md, design/issues/summary.md]
after: [T-4759]
usage:
  source: log
  seconds: 49
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 81
      output: 1881
      cache_read: 484586
      cache_write: 16912
      cost: 0.2702
---
# T-4761 I-0603 is closed with what fixed it

## Work

Waits for T-4759, whose fix and test the reason names.

Close I-0603 with `flai issue close I-0603 --reason`, naming the change to `mdlint.Load` and the test that reproduces the cause. Say that the fix differs from the issue's proposal: a `.markdownlint.*` file wins even when the cli2 file has a `config` key, as in markdownlint-cli2.

The issue came from the authstar project, which keeps its ignore list in `scripts/lint-md.markdownlint-cli2.yaml` to work around it. Say in the reason that it can move the list back to its root once it runs a flai release with the fix. Write nothing in that project.

## Done when

- I-0603 is closed, with a reason that says what fixed it.
- `design/issues/summary.md` agrees with the issue, as `flai check --strict` finds.

## Notes
