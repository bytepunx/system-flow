---
id: T-5086
type: task
nature: improvement
title: A chart whose source flai could not read shows flai's reason on the page
status: backlog
parent: S-1178
owner: alex
created: 2027-01-02T12:57:03Z
updated: 2027-01-02T12:57:11Z
transitions: []
stream: S-1178
tags: [dashboard]
touches: [flaiover/src/lib/viz/charts.ts, flaiover/src/lib/viz/charts.test.ts, "flaiover/src/routes/charts/[kind]/+page.svelte", "flaiover/src/routes/charts/[kind]/charts.svelte.test.ts", design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-5085]
---
# T-5086 A chart whose source flai could not read shows flai's reason on the page

## Work

It waits for T-5085, which puts `unread` in the report this page draws from.

The charts page, `flaiover/src/routes/charts/[kind]/+page.svelte`, sends the operator to `flai stats` for a reason in two notices, and a third says `flai stats` warns of it. Give each the reason itself, as flai sent it, and take the mention of the command out.

| Chart | Notice | Source | What changes |
|-------|--------|--------|--------------|
| Coordination | `conflicts-unread` | `conflict-log` | Says the log could not be read, that the chart draws no conflicts, and why |
| Touches Drift | `drift-none` | `git` | Says git could not be read, that the chart draws no drift, and why |
| Digest | `digest-none` | `digest` | With an entry, says flai could not read the digest, and why, and offers no upgrade, since none would help. With no entry it is an older flai, and the notice offers the upgrade alone |
| Merge Queue | `queue-none` | `merge-queue-log` | With an entry, says flai could not read the queue's event log, and why. With none it stays as it is |

- Add `unread` to `Report` in `flaiover/src/lib/viz/charts.ts`, optional, with a function beside `hasDigest` that gives a source's reason or nothing.
- Show the reason as text, never as markup, on a line of its own that wraps, since it holds a path.
- A flai older than T-5085 sends no `unread`. Coordination and Touches Drift then say what they could not read, and draw `UpgradeNotice` for the reason, as the page does for every other thing an older flai does not send.
- Rework draws from both logs too, and leaves out a value flai could not read. Its page names no command, so it stays as it is.

Describe the four notices in `design/system/flaiover-dashboard.md`, in the row of `/charts/digest` and the paragraph on the charts that names `drift-none` and `conflicts-unread`, and in `docs/users/flaiover.md`, in the list of what the page shows and under **The conflict log**. All but that list name the command today.

## Done when

- [ ] A test reproduces I-0553 on the page: with the conflict log unread, and with git unread, the notice shows the reason flai sent, and the page names no `flai stats` in it.
- [ ] Tests cover Digest and Merge Queue with an entry and without one, and that the upgrade is offered only without one.
- [ ] Tests cover an older flai: no `unread` key, with `coordination.logged` false and with no drift.
- [ ] A test covers a reason with angle brackets, shown as text, and an entry for another chart's source, which shows nothing here.
- [ ] The two documents describe the notices, and `flai test` on the changed paths passes.

## Notes
