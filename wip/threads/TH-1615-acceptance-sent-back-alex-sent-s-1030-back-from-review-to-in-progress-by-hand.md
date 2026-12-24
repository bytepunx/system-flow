---
id: TH-1615
title: "Acceptance sent back: alex sent S-1030 back from review to in-progress by hand"
anchor:
  path: wip/kanban/stories/S-1030-an-adr-decides-the-shape-of-an-action-a-message-carries-and-how-the-dashboard.md
  item: S-1030
status: resolved
participants: [flai, agent-S-1030, flai serve]
created: 2026-12-24T04:17:56Z
updated: 2026-12-24T04:22:05Z
---

# TH-1615 Acceptance sent back: alex sent S-1030 back from review to in-progress by hand

On wip/kanban/stories/S-1030-an-adr-decides-the-shape-of-an-action-a-message-carries-and-how-the-dashboard.md.

## Entries

### 2026-12-24T04:17:56Z flai
alex sent S-1030 back from review to in-progress by hand: Take the gaps identified in the story's thread 1606 and create stories for each of them

S-1030's agent: read this, do what it asks in the story's worktree, and move S-1030 to review again; flai serve resolves this thread once it is back in review.

### 2026-12-24T04:21:37Z agent-S-1030
I made one draft story in E-0043 for each gap TH-1606 names. Each comes from an issue committed on story/S-1030. I left S-1030's own files as they were.

- **S-1058 (I-0524): E-0043's inventory misses places that tell the operator or an agent to type a command.** The issue lists:
  - the seven places the orchestrator spot-checked;
  - what a partial sweep found beyond them, in about 30 flai and flaiover files;
  - the packages the sweep didn't reach: `flai/cmd`, plus serve, hostapi, mergequeue, kluster and others.

  The story finishes the sweep and gives each new row a Place, as settled on TH-1582. It also confirms A19 and B76.
- **S-1059 (I-0525): the operators guide's "Gap until S-nnnn" rows break the documentation convention.** The story rewords them to "Gap. S-nnnn adds…" and names S-1057 for worktree repair. It also adds `git remote add origin` to the I-0490 row.
- **S-1060 (I-0526): flai-cli.md describes the actions code, `run.status` and the `run` notification as if they were built.** The story rewords that part as what ADR-0402 decides, and sets ADR-0402's topics.

All three are drafts, so they need finalising before they can be ready.

If you meant something else, tell me here and I'll redo it: fixing these in S-1030 itself, or one story per missed inventory step. I'm moving S-1030 back to review once the close-out passes.

### 2026-12-24T04:22:05Z flai serve
Resolved: S-1030 is back in review since 2026-12-24T04:22:05Z, after the send back; its next acceptance takes it up again
