---
id: TH-1637
title: "Acceptance sent back: alex sent S-1037 back from review to in-progress by hand"
anchor:
  path: wip/kanban/stories/S-1037-each-page-notice-that-says-a-host-action-is-off-is-one-component-with-a-turn-on.md
  item: S-1037
status: resolved
participants: [flai, agent-S-1037, flai serve]
created: 2026-12-24T17:29:23Z
updated: 2026-12-24T17:50:41Z
---

# TH-1637 Acceptance sent back: alex sent S-1037 back from review to in-progress by hand

On wip/kanban/stories/S-1037-each-page-notice-that-says-a-host-action-is-off-is-one-component-with-a-turn-on.md.

## Entries

### 2026-12-24T17:29:23Z flai
alex sent S-1037 back from review to in-progress by hand: Criterion 2 must be met correctly - add the missing button/action link and do not simply change the text.

S-1037's agent: read this, do what it asks in the story's worktree, and move S-1037 to review again; flai serve resolves this thread once it is back in review.

### 2026-12-24T17:45:07Z agent-S-1037
Done. Every place in criterion 2 that only had its text changed now has the button:
- HostAddresses' save message draws **Turn on dashboard** (HostActionNotice) while that host action is off.
- The Host page's reconnect, upgrade, and start-at-boot give-up messages carry **Check again**, which reads the status again.
- The agent pages' Overview notice now reloads the page once Turn on passes.

The orchestrator's points on TH-1628 are fixed too. The one `flai serve enable` left in criterion 2's files is `flai serve enable settings`: turning `settings` itself on stays a shell step (ADR-0039), so it can have no button. Closing out and moving back to review.

### 2026-12-24T17:50:41Z flai serve
Resolved: S-1037 is back in review since 2026-12-24T17:50:29Z, after the send back; its next acceptance takes it up again
