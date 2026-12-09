---
id: T-3842
type: task
nature: remediation
title: Close I-0434 with what fixed it
status: done
parent: S-0913
owner: alex
created: 2026-12-09T05:06:02Z
updated: 2026-12-09T16:05:57Z
transitions:
  - to: ready
    at: 2026-12-09T16:05:48Z
    by: agent-S-0913
  - to: in-progress
    at: 2026-12-09T16:05:49Z
    by: agent-S-0913
  - to: done
    at: 2026-12-09T16:05:57Z
    by: agent-S-0913
stream: S-0913
tags: [issues]
touches: [design/issues/I-0434-flai-guard-refuses-a-story-s-agent-a-bash-line-that-names-a-path-under-flai.md, design/issues/summary.md]
after: [T-3839]
usage:
  source: log
  seconds: 8
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 270
      cache_read: 263739
      cache_write: 3875
      cost: 0.0891
---
# T-3842 Close I-0434 with what fixed it

## Work

Second layer: it waits for T-3839, whose fix the reason names. It shares no path with the docs task and runs beside it.

In the story's worktree, run `flai issue close I-0434 --commit --reason "<reason>"`. The reason says that flai guard's parser split a command at a brace inside a word, so a path after a brace expansion was read as the program. It also says that the parser now keeps a brace expansion in its word, with the test that reproduces the line.

## Done when

- I-0434 is closed, and its reason names the fix and its test.
- The close is committed on the story's branch.

## Notes
