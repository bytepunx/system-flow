---
id: T-3900
type: task
nature: improvement
title: Close I-0421 with the reason naming the notification and the review page's re-read
status: done
parent: S-0910
owner: alex
created: 2026-12-09T05:09:08Z
updated: 2026-12-09T17:17:48Z
transitions:
  - to: ready
    at: 2026-12-09T17:04:15Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T17:17:43Z
    by: system-flow
  - to: done
    at: 2026-12-09T17:17:48Z
    by: agent-S-0910
stream: S-0910
tags: [issues]
touches: [design/issues/I-0421-the-review-page-reads-a-state-s-runs-job-only-when-it-loads-so-a-job-that.md, design/issues/summary.md]
after: [T-3898, T-3899]
usage:
  source: log
  seconds: 5
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2
      output: 317
      cache_read: 281305
      cache_write: 3644
      cost: 0.0872
---
# T-3900 Close I-0421 with the reason naming the notification and the review page's re-read

## Work

Close I-0421 once the fix is in: `flai issue close I-0421 --reason "<reason>"` in the story's worktree, the reason naming the ADR T-3897 wrote, the `resolve` notification with step `state` that T-3898 added, and the review page's re-read that T-3899 added. It waits for T-3898 and T-3899 because the reason names what they built, and closing before them would claim a fix not yet made.

## Done when

- I-0421's status is closed, its reason names the ADR and both changes, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
