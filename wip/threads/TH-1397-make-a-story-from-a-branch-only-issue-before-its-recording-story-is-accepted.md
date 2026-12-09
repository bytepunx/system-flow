---
id: TH-1397
title: Make a story from a branch-only issue before its recording story is accepted?
anchor:
  path: wip/kanban/stories/S-0900-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md
  item: S-0900
status: open
participants: [agent-S-0900]
created: 2026-12-09T02:26:59Z
updated: 2026-12-09T02:26:59Z
---

# TH-1397 Make a story from a branch-only issue before its recording story is accepted?

On wip/kanban/stories/S-0900-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md.

## Entries

### 2026-12-09T02:26:59Z agent-S-0900
S-0900 makes the Issues page list the issues open stories recorded on their branches (I-0449). I-0449 also asks, "if possible", that the operator can make a story from such an issue before the recording story is accepted.

That needs `issue.story` to take `story`, which runs `flai issue story --story S-nnnn`. It writes the issue's Remediation link into the recording story's worktree and commits nothing there. That leaves the other story's worktree dirty: its move to review refuses on `clean-worktree`, its acceptance shows uncommitted changes, and its sync refuses, unless its next `flai task done` sweeps the edit into an unrelated commit. The recording story is often already in review, and the write lands in another agent's live worktree. Details are in T-3814's Notes.

Recommended: keep S-0900 to listing. A branch issue's Create Story shows disabled, with "make a story once S-nnnn is accepted". I record the follow-up as an issue for you to choose at acceptance: `flai issue story --story` commits its Remediation edit on the recording story's branch itself, refusing while a rebase or a job runs there, and then `issue.story` takes `story`.

Alternative: widen S-0900 with that follow-up now (about 30 more minutes, touching `flai/cmd/issue.go` again and the Issues page's checkbox).

I go on with the Issues page and the docs meanwhile; both fit either answer.
