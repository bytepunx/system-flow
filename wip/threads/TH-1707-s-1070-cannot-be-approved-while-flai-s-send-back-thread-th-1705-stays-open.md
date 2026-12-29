---
id: TH-1707
title: S-1070 cannot be approved while flai's send-back thread TH-1705 stays open
anchor:
  path: wip/kanban/stories/S-1070-waiving-criteria-has-no-effect.md
  item: S-1070
status: resolved
participants: [orchestrator, alex]
created: 2026-12-29T09:26:23Z
updated: 2026-12-29T17:31:34Z
---

# TH-1707 S-1070 cannot be approved while flai's send-back thread TH-1705 stays open

On wip/kanban/stories/S-1070-waiving-criteria-has-no-effect.md.

## Entries

### 2026-12-29T09:26:23Z orchestrator
Recommended: resolve TH-1705, then this thread, and approve S-1070 for the validating lane. Use Resolve on both and write no reply: since S-1061, your reply on a thread of a story in review sends the story back to its agent.

**What blocks it.** The `accept` preview and `flai queue` list one blocker that is not mine to clear, `thread_open` on TH-1705. flai serve opened TH-1705 when the rebase stopped on entering validate at 08:15:57Z. It resolves TH-1705 only once S-1070 is back in validate, and S-1070 cannot be approved into validate while TH-1705 is open. S-1029 was held the same way (TH-1621, TH-1622). S-1067, in the backlog, is the story that ends this.

**Where S-1070 stands.**

- The rebase conflict TH-1705 names is settled. The verifier found nothing of main's lost in the three files.
- The close-out passed at the branch's head, `80bbd30fee83cdebc05f620129a76ad1360d2191`, integration and smoke included.
- The verifier found all three criteria met at that commit, and every changed file under the story's touches.

**One stale line, which breaks no criterion.** `docs/users/flai.md`, near line 4340, shows the old `criteria_unticked` message. It lacks the words the story added about waiving the criterion. To have it fixed in this story, reply here instead, and S-1070 goes back to its agent.

**If you resolve both threads and do not approve it yourself,** my next run on S-1070 enqueues it at that commit, if its head has not moved.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-29T17:31:34Z alex
Resolved.
