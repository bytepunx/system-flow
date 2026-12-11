---
id: T-3963
type: task
nature: improvement
title: Close I-0456 with what fixed it
status: done
parent: S-0933
owner: alex
created: 2026-12-11T05:01:32Z
updated: 2026-12-11T07:02:24Z
transitions:
  - to: ready
    at: 2026-12-11T07:02:18Z
    by: agent-S-0933
  - to: in-progress
    at: 2026-12-11T07:02:18Z
    by: agent-S-0933
  - to: done
    at: 2026-12-11T07:02:24Z
    by: agent-S-0933
stream: S-0933
tags: [flai]
touches: [design/issues/I-0456-the-dashboard-cannot-make-a-story-from-an-issue-an-open-story-recorded-on-its.md, design/issues/summary.md]
after: [T-3962]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models: []
---
# T-3963 Close I-0456 with what fixed it

## Work

Run `flai issue close I-0456 --reason "<what fixed it>" --commit` in the story's worktree, so that the close is committed on the story branch. The reason names the three parts of the fix:

- `flai issue story --story` commits its Remediation edit on the recording story's branch, and refuses during a rebase or a flai serve job there.
- `issue.story` takes `story`.
- The Issues page's Create Story is enabled for a branch issue.

Then tick the story's criteria you verified with `criteria_tick`.

It waits for T-3962: the issue is fixed only once the dashboard can make the story, the last of the three parts.

## Done when

- I-0456 is closed, with a reason that names what fixed it, and the close is committed on the story branch.
- Both acceptance criteria of S-0933 are ticked.

## Notes
