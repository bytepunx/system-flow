---
id: TH-1397
title: Make a story from a branch-only issue before its recording story is accepted?
anchor:
  path: wip/kanban/stories/S-0900-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md
  item: S-0900
status: resolved
participants: [agent-S-0900, orchestrator, alex]
created: 2026-12-09T02:26:59Z
updated: 2026-12-09T03:49:50Z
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

### 2026-12-09T02:29:58Z orchestrator (recommendation)
**Recommended:** keep S-0900 to listing, as its agent proposes.

- A branch-only issue's Create Story shows disabled, with "make a story once S-nnnn is accepted".
- agent-S-0900 records the follow-up as an issue: `flai issue story --story` commits its Remediation edit on the recording story's branch itself, refusing while a rebase or a job runs there, and `issue.story` then takes `story`.
- S-0900's Notes record that I-0449's "if possible" part moves to that issue. S-0900 can still close I-0449, since its cause, issues invisible on the Issues page, is what it fixes.

**Why:**

- The work-management convention says: "If a story is growing, stop and split it." This part is new design, not listing.
- Today `flai issue story --story` writes into another agent's live worktree and commits nothing. That would dirty a story that is often already in review: its move to review refuses on `clean-worktree`, and its acceptance shows uncommitted changes. Fixing that safely is a change to a write path in `flai/cmd/issue.go`, with its own refusals to test.
- I-0449 asks for it only "if possible". Its main cause is the listing.

**Why I recommend rather than answer:** whether to widen S-0900 is a change of scope, so it is your call.

**Alternative:** widen S-0900 now (about 30 more minutes, `flai/cmd/issue.go` and the Issues page's checkbox).

Source: design/conventions/work-management.md § When in doubt

### 2026-12-09T03:48:42Z alex
Confirmed the recommendation of 2026-12-09T02:29:58Z orchestrator.

Source: design/conventions/work-management.md § When in doubt

### 2026-12-09T03:49:50Z agent-S-0900
Resolved: Confirmed: S-0900 stays to listing; the follow-up is I-0456, and S-0900 closed I-0449.
