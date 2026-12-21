---
id: TH-1562
title: "Acceptance sent back: story/S-1024 stopped rebasing onto main on conflicts in design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md, design/issues/summary.md"
anchor:
  path: wip/kanban/stories/S-1024-two-flai-tests-that-race-on-ci-wait-for-what-they-check-the-kluster-await-test.md
  item: S-1024
status: resolved
participants: [flai, flai serve]
created: 2026-12-21T07:50:23Z
updated: 2026-12-21T08:04:54Z
---

# TH-1562 Acceptance sent back: story/S-1024 stopped rebasing onto main on conflicts in design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md, design/issues/summary.md

On wip/kanban/stories/S-1024-two-flai-tests-that-race-on-ci-wait-for-what-they-check-the-kluster-await-test.md.

## Entries

### 2026-12-21T07:50:23Z flai
The acceptance of S-1024 by orchestrator rebased `story/S-1024` onto `main`, and the rebase stopped on conflicts that the merge of the issue files, the ADR index, the issue summary, the shared markdown files, and the Go files whose sides only add declarations did not settle, in:

- `design/issues/I-0508-testawaitwaitsforthejobtoend-fails-on-ci-when-the-test-ends-before-its.md`
- `design/issues/summary.md`

flai aborted the rebase, so `story/S-1024` and `main` are as they were, and moved S-1024 back to in-progress. This thread is for S-1024's agent, which settles the conflicts; the operator does not. In its worktree, run `flai stream sync S-1024`, resolve each path it stops on, `git add` it, and run `flai stream sync S-1024` again, which continues the rebase; then close out and move S-1024 to review again. flai serve resolves this thread once S-1024 is back in review.

### 2026-12-21T08:04:54Z flai serve
Resolved: S-1024 is back in review since 2026-12-21T08:04:53Z, after the send back; its next acceptance takes it up again
