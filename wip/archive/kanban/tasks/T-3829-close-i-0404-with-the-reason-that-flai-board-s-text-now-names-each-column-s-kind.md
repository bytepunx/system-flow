---
id: T-3829
type: task
nature: improvement
title: Close I-0404 with the reason that flai board's text now names each column's kind
status: done
parent: S-0907
owner: alex
created: 2026-12-09T05:04:59Z
updated: 2026-12-09T20:26:35Z
transitions:
  - to: ready
    at: 2026-12-09T20:26:28Z
    by: agent-S-0907
  - to: in-progress
    at: 2026-12-09T20:26:29Z
    by: agent-S-0907
  - to: done
    at: 2026-12-09T20:26:35Z
    by: agent-S-0907
stream: S-0907
tags: [flai, issues]
touches: [design/issues/I-0404-flai-board-s-text-shows-each-column-s-place-and-limit-but-not-its-kind-which.md]
after: [T-3827, T-3828]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 798
      cache_read: 511724
      cache_write: 14640
      cost: 0.2354
---
# T-3829 Close I-0404 with the reason that flai board's text now names each column's kind

## Work

Run `flai issue close I-0404 --reason "<reason>"` in the story's worktree, the reason saying that `flai board`'s text prints each column's kind in its header, naming the test T-3827 added. It waits for T-3827 and T-3828 so that the issue is closed only once the fix and its documentation are in.

## Done when

- I-0404's status is closed, with the reason naming the fix and its test.
- `flai check --strict` passes on the story.

## Notes
