---
id: T-4071
type: task
nature: improvement
title: Move the Issues page from the rail's Documentation group to Flow, after Inbox
status: cancelled
parent: S-0964
owner: alex
created: 2026-12-14T20:29:26Z
updated: 2026-12-14T20:32:47Z
transitions:
  - to: cancelled
    at: 2026-12-14T20:32:47Z
    by: agent-S-0964
stream: S-0964
tags: [dashboard]
touches: [flaiover/src/lib/sitemenu.ts, flaiover/src/lib/sitemenu.test.ts]
after: [T-4070]
---
# T-4071 Move the Issues page from the rail's Documentation group to Flow, after Inbox

## Work

In `flaiover/src/lib/sitemenu.ts`, move the `issues` page (Issues, `CircleAlertIcon`, path `/docs/design/issues`, href `design/issues/summary.md` in the document viewer) out of the Documentation group's pages and into the Flow group's, directly after `inbox`. Keep its key, path, and href. Update the file's header comment to say Flow lists Issues beneath Inbox (S-0964).

`locate` walks the groups in order and Flow comes first, so `/docs/design/issues/...` then locates in Flow, page `issues`, while the rest of `/docs` stays in Documentation through its `also`.

In `flaiover/src/lib/sitemenu.test.ts`, update the expected pages and hrefs of Flow and Documentation, the `locate` expectations for the issues paths (group `flow`), and the Flow indices that shift by one (`pages[3]` Charts becomes `pages[4]`, `pages[4]` Workflow becomes `pages[5]`). Add a case that Issues follows Inbox in Flow and is absent from Documentation.

Waits for T-4070, which the story's agent wrote at the same time and which touches the same two files: this task duplicates it, and is proposed for cancellation on the plan's thread once T-4070 is done.

## Done when

- Flow's pages are Board, Assistant, Inbox, Issues, Charts, Workflow, and Documentation's are System, Conventions, ADRs, Search.
- `locate('/docs/design/issues/summary.md')` gives group `flow`, page `issues`; `locate('/docs/design/system/overview.md')` still gives group `documentation`.
- `flai test` on the two paths passes, with the flaiover lint.

## Notes
- 2026-12-14T20:32:47Z: moved to cancelled: Duplicate of T-4070, which moved the issues page in SITE_MENU and updated sitemenu.test.ts (commit 824dd03); the planner wrote it a second after T-4070 (TH-1476, D-0583)
