---
id: TH-1605
title: "Acceptance sent back: alex sent S-1029 back from review to in-progress by hand"
anchor:
  path: wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md
  item: S-1029
status: resolved
participants: [flai, agent-S-1029, flai serve]
created: 2026-12-23T20:44:33Z
updated: 2026-12-23T21:04:59Z
---

# TH-1605 Acceptance sent back: alex sent S-1029 back from review to in-progress by hand

On wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md.

## Entries

### 2026-12-23T20:44:33Z flai
alex sent S-1029 back from review to in-progress by hand: Please address the stale design documentation

S-1029's agent: read this, do what it asks in the story's worktree, and move S-1029 to review again; flai serve resolves this thread once it is back in review.

### 2026-12-23T21:04:57Z agent-S-1029
Fixed at 065d075. Several design sections still said a conflicted rebase sends the story back. They now say what ADR-0401 does:
- strategic-agents.md: what the orchestrator sees after a resolve job, flai accept's conflict row (the --lane exception), and the merger's fallback.
- workflow-agents.md: the state job.
- workflow.md: the state-job send-back and the acceptance's send-back.
- flaiover-dashboard.md and docs/users/flaiover.md: the resolve box.

The review page had the same fault, so I fixed it too:
- A resolve job that kept a conflict in review said 'ready to accept'.
- A lane return with the approval kept read 'Not sent back: rebase failed'.

Both now show a held end in the warning colour, with tests. The close-out passed every step at 065d075, integration included.

### 2026-12-23T21:04:59Z flai serve
Resolved: S-1029 is back in review since 2026-12-23T21:04:58Z, after the send back; its next acceptance takes it up again
