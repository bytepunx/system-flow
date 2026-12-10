---
id: T-3894
type: task
nature: improvement
title: Close I-0429 with the reason that verify's when now carries a queue tier's when, and queue and when are retired
status: done
parent: S-0917
owner: alex
created: 2026-12-09T05:08:22Z
updated: 2026-12-10T20:36:14Z
transitions:
  - to: ready
    at: 2026-12-10T20:36:00Z
    by: agent-S-0917
  - to: in-progress
    at: 2026-12-10T20:36:00Z
    by: agent-S-0917
  - to: done
    at: 2026-12-10T20:36:14Z
    by: agent-S-0917
stream: S-0917
tags: [flai, issues]
touches: [design/issues/I-0429-the-workflow-file-s-verify-has-no-path-condition-so-a-queue-tier-that-gives.md]
after: [T-3874, T-3878, T-3880, T-3885]
usage:
  source: log
  seconds: 14
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 647
      cache_read: 334582
      cache_write: 11957
      cost: 0.1755
---
# T-3894 Close I-0429 with the reason that verify's when now carries a queue tier's when, and queue and when are retired

## Work

Run `flai issue close I-0429 --reason "<reason>"` in the story's worktree. The reason names the new ADR, the `verify.when` key, the mapping that carries a `queue` tier's `when` over to it, and the test T-3874 added that reproduces I-0429. It waits for T-3885 and T-3888, so that the issue is closed only once the fix, this repository's migration, and the documentation are in. If T-3888 moved to a story of its own, it waits for T-3874, T-3878, T-3880, and T-3885 instead, and the reason names that story.

## Done when

- I-0429's status is closed, with the reason naming the fix and its test.
- `flai check --strict` passes on the story.

## Notes
