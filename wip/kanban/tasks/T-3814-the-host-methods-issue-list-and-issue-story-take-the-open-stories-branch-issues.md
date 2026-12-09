---
id: T-3814
type: task
nature: remediation
title: "The host methods issue.list and issue.story take the open stories' branch issues: issue.list an open_stories option, issue.story the recording story"
status: in-progress
parent: S-0900
owner: alex
created: 2026-12-09T00:36:08Z
updated: 2026-12-09T02:04:01Z
transitions:
  - to: ready
    at: 2026-12-09T02:04:01Z
    by: agent-S-0900
  - to: in-progress
    at: 2026-12-09T02:04:01Z
    by: agent-S-0900
stream: S-0900
tags: [flai, hostapi]
touches: [flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/writes_test.go]
after: [T-3813]
---
# T-3814 The host methods issue.list and issue.story take the open stories' branch issues: issue.list an open_stories option, issue.story the recording story

## Work

In `flai/internal/hostapi/writes_items.go`:

- `issue.list` takes a boolean `open_stories` and passes the flag T-3813 adds to `flai issue list`. It refuses `open_stories` with `story`.
- `issue.story` takes an optional `story`, checked with `needStory` in `flai/internal/hostapi/writes_spec.go`, and passes `--story`. The dashboard can then make a story from an issue that lives only on that story's branch. `flai issue story --story` and the MCP tool already read the issue from that worktree.

Check what a story made on main from a branch-only issue leaves behind:

- the link from its Goal to an issue file main does not hold yet, and whether `flai check --strict` on main reports it;
- the Remediation section `flai issue story` leaves uncommitted in the recording story's worktree.

If `flai check` reports the link, or the recording story's close-out would stop on the uncommitted edit, do not widen the task. Ask on a thread on S-0900 with your recommendation, and leave `story` out of `issue.story` until it is answered.

It waits on T-3813 because `issue.list` passes the flag that task adds.

## Done when

- `flai/internal/hostapi/writes_test.go` covers `issue.list` with `open_stories`, its refusal with `story`, and `issue.story` with `story`. Each case asserts the arguments of the command the method runs, as the existing cases do.
- `TestIssueMethodsWithTheirOptionsLeftOut` still passes.
- What the check found about the link and the Remediation edit is written in this task's Notes.
- `flai test` passes on the changed paths.

## Notes
