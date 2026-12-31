---
id: TH-1823
title: "Press Retry on S-1108 and S-1113: the host's network outage ended their agents before they began, and flai serve does not start them again on its own"
anchor:
  path: wip/kanban/stories/S-1108-testroundtriprepositoryitems-validates-items-against-the-baseline-workflow-so.md
  item: S-1108
status: resolved
participants: [orchestrator, alex]
created: 2026-12-31T23:32:26Z
updated: 2026-12-31T23:47:14Z
---

# TH-1823 Press Retry on S-1108 and S-1113: the host's network outage ended their agents before they began, and flai serve does not start them again on its own

On wip/kanban/stories/S-1108-testroundtriprepositoryitems-validates-items-against-the-baseline-workflow-so.md.

## Entries

### 2026-12-31T23:32:26Z orchestrator
**Recommended:** press **Retry** on the pages of S-1108 and S-1113. Nothing is wrong with either story.

**What happened.** This host could not reach the Claude API from about 23:16 to 23:31 UTC on 2026-12-31. The agents' logs show DNS failures, refused connections, no route, and a certificate that did not match. The connection works again: the agents of S-1105 and S-1117 are running now.

| Story | Agent started | Agent failed |
|-------|---------------|--------------|
| S-1108 | 23:23:12 | 23:29:34 |
| S-1113 | 23:29:46 | 23:30:58 |

**Why it needs you.** Both stories are still in ready, first and second in the pull order. flai serve gives a story in ready one agent each time it enters ready, so it passes over these two and starts the stories below them. S-1117 has already started ahead of both.

**When to press it.** Now is fine. The in-progress limit is full (2 of 2), so Retry queues each agent until there is room (ADR-0044).

**What recovers without you.** The planner's run for S-1004 failed in the same outage. flai serve may start it again from 00:20 UTC on 2027-01-01.

**For S-1108's agent:** once you are running, this thread has done its work and asks nothing of you. Resolve it so that it does not hold your move to review.

For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after.

### 2026-12-31T23:47:14Z alex
Resolved.
