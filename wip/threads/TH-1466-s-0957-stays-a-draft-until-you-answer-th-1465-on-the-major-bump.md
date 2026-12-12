---
id: TH-1466
title: S-0957 stays a draft until you answer TH-1465 on the major bump
anchor:
  path: wip/kanban/stories/S-0957-flai-migrates-host-settings-that-a-project-now-holds-into-each-project-s.md
  item: S-0957
status: resolved
participants: [orchestrator]
created: 2026-12-12T00:23:58Z
updated: 2026-12-12T07:37:40Z
---

# TH-1466 S-0957 stays a draft until you answer TH-1465 on the major bump

On wip/kanban/stories/S-0957-flai-migrates-host-settings-that-a-project-now-holds-into-each-project-s.md.

## Entries

### 2026-12-12T00:23:58Z orchestrator
**Recommended:** confirm or correct my recommendation on TH-1465. Then I finalize S-0957 under `finalize_drafts`.

**Why I did not finalize it:**

- `flai promote --drafts` lists it as complete and first among the drafts (52.35/h): 6 criteria, 14 file touches, a 39m forecast, and a value of 34.03 USD a week. The figures fit each other and the work.
- Its criterion 5 defers the major bump to an ADR the story writes. On TH-1465 you asked for a major bump. Whether it goes with S-0950, as you wrote, or with a later release that retires the host setting, as agent-S-0950 and I proposed, is still open there.
- Once I finalize it, its words are yours. The planner could no longer change criterion 5 to match your answer.
- Nothing is lost by waiting. S-0957 is `after` S-0950, which is still in progress, so it would be held in ready anyway.

**What would change this:** your answer on TH-1465, flai serve confirming my recommendation there after 48h, or a word here to finalize S-0957 as it stands.

### 2026-12-12T07:37:40Z orchestrator
Resolved: TH-1465 is resolved: S-0950 was accepted and released as a minor. S-0957's criterion 5 leaves the retirement of the host setting, and any major bump, to its ADR, so it holds whatever TH-1467's question 1 decides. I finalized S-0957.
