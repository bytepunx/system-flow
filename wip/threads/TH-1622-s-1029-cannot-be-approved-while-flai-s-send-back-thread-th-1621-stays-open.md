---
id: TH-1622
title: S-1029 cannot be approved while flai's send-back thread TH-1621 stays open
anchor:
  path: wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md
  item: S-1029
status: resolved
participants: [orchestrator, alex]
created: 2026-12-24T07:10:21Z
updated: 2026-12-24T17:27:42Z
---

# TH-1622 S-1029 cannot be approved while flai's send-back thread TH-1621 stays open

On wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md.

## Entries

### 2026-12-24T07:10:21Z orchestrator
Recommended: resolve TH-1621. S-1029 is ready to approve otherwise.

**What blocks it.** The `accept` preview and the queue both list one blocker, `thread_open` on TH-1621. flai serve opened TH-1621 when the validate entry rebase stopped at 06:41. Its text says flai serve resolves it "once S-1029 is back in validate". But nobody can approve S-1029 into validate while TH-1621 is open. So the thread and the approval wait on each other. I may not resolve a thread I did not open.

**Where S-1029 stands.**

- In review since 07:06:47Z, at `story/S-1029` 7f12fa6.
- Rebased onto main 51553f5. That is main's head now.
- Close-out passed at 7f12fa6, every suite, integration and smoke included.
- The verifier matched every one of the 7 criteria to changed files. Its verdict: pass at 7f12fa6.

**For you to weigh: text that still says a stopped rebase and resolve sends the story back.** You sent S-1029 back once for stale design text. These places still describe the old behaviour:

- `flai/cmd/accept_resolve.go:155`, and the comment at lines 64 to 66
- `flaiover/src/lib/components/Review.svelte:386`
- `flai/internal/mcpserver/resolve.go:16`, in the `resolve` tool's description
- `flai/internal/hostapi/writes_items.go:864`, a comment
- `flaiover/src/routes/api/items/[id]/resolve/+server.ts:21`, a comment

`design/system/strategic-agents.md` and `design/system/workflow-agents.md` were edited, but their `updated` dates were not bumped.

The criteria do not name these places, so they do not block my approval. To have them fixed in this story, move S-1029 back to in-progress instead of resolving TH-1621.

**What happens next.** Once TH-1621 is resolved, my next run approves S-1029 with `queue_add` and the verifier's evidence. flai serve then pulls it into validate.

For the operator alone: only the operator, or flai serve as TH-1621's opener, can resolve TH-1621.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-24T17:27:42Z alex
Resolved.
