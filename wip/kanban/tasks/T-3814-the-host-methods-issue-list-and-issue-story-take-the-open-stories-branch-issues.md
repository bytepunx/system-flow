---
id: T-3814
type: task
nature: remediation
title: "The host methods issue.list and issue.story take the open stories' branch issues: issue.list an open_stories option, issue.story the recording story"
status: done
parent: S-0900
owner: alex
created: 2026-12-09T00:36:08Z
updated: 2026-12-09T02:27:21Z
transitions:
  - to: ready
    at: 2026-12-09T02:04:01Z
    by: agent-S-0900
  - to: in-progress
    at: 2026-12-09T02:04:01Z
    by: agent-S-0900
  - to: done
    at: 2026-12-09T02:27:21Z
    by: agent-S-0900
stream: S-0900
tags: [flai, hostapi]
touches: [flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_test.go]
after: [T-3813]
usage:
  source: log
  seconds: 1400
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 69
      output: 19554
      cache_read: 3824972
      cache_write: 196529
      cost: 2.3183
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

- `issue.list` takes `open_stories` and passes `--open-stories`; with `story` it is refused before flai runs. `TestIssueListWithOpenStories` and two `refused` cases in `flai/internal/hostapi/writes_test.go` cover it.
- The link from a new story's Goal to an issue main does not hold yet: `flai check --strict` does not report it. No rule in `flai/internal/check` resolves a relative link in a work item's body; the only link checks are the ADR index, the analysis index, and `narrative.index`. The link resolves once the recording story is accepted, and stays broken, unreported, if it is cancelled.
- The Remediation edit is a blocker. `flai issue story --story` writes it in the recording story's worktree and commits nothing there (`flai/cmd/issue.go`, "an issue in another story's worktree is that story's to commit"). The recording story's next `flai task done` would commit it under an unrelated message; with no task left, the move to review refuses on `clean-worktree`, acceptance shows `WorktreeUncommitted`, and `flai stream sync` refuses a dirty worktree. A branch issue's recording story is often in review, so a click on the Issues page would leave it unacceptable, and the write lands in another agent's live worktree.
- So `story` is left out of `issue.story`, and the question is on TH-1397. The Issues page shows a branch issue's Create Story disabled until its recording story is accepted (T-3815).
