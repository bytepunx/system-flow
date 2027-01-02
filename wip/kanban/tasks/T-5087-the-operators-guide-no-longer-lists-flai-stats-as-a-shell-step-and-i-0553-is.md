---
id: T-5087
type: task
nature: improvement
title: The operators guide no longer lists flai stats as a shell step, and I-0553 is closed
status: backlog
parent: S-1178
owner: alex
created: 2027-01-02T12:57:17Z
updated: 2027-01-02T12:57:26Z
transitions: []
stream: S-1178
tags: [docs]
touches: [docs/operators/index.md, design/system/flaiover-dashboard.md, design/issues/I-0553-a-chart-that-cannot-read-the-conflict-log-or-git-sends-the-operator-to-flai.md, design/issues/summary.md]
after: [T-5085, T-5086]
---
# T-5087 The operators guide no longer lists flai stats as a shell step, and I-0553 is closed

## Work

It waits for T-5085 and T-5086, since it says what they do. T-5086 also changes `design/system/flaiover-dashboard.md`.

Once the page shows the reason, nothing sends the operator to `flai stats` for it.

- **The shell list.** In `docs/operators/index.md`, the table under "What you still do in a shell" has a row for reading why a chart draws no conflicts or no touches drift, with `flai stats`. Take it out.
- **What is left in a shell.** When a line of the conflict log or the merge queue's log is damaged, the reason asks for that line to be corrected or removed, and the dashboard has no action for it. flai writes both files itself and no issue records such a line, so this story adds no button. [ADR-0385](../../../design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md) asks for such a step to be recorded: file it with `flai issue new`, and give it a row in the same table that links the issue.
- **The inventory.** In `design/system/flaiover-dashboard.md`, rows B153 and C38 of the inventory of shell steps say that the page could show the warnings of `stats.get`. Say in both that it does, and since which story.
- **The issue.** Close I-0553 with `flai issue close I-0553 --reason`, saying that the report carries the reason and the chart shows it.

## Done when

- [ ] The shell list has no row for `flai stats`, and `flaiover/src/lib/no-host-commands.test.ts` passes without it, so no page shows that command to type.
- [ ] The shell list has a row for correcting a damaged line of either log, linked to an open issue that records it.
- [ ] Rows B153 and C38 name S-1178 and what it did.
- [ ] I-0553 is closed with its reason, and `design/issues/summary.md` no longer lists it.
- [ ] `flai check --strict` and the markdown lint pass on the changed files.

## Notes
