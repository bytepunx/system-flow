---
id: TH-1912
title: "Plan for S-1178: a chart says itself why flai could not read what it draws from, in three tasks"
anchor:
  path: wip/kanban/stories/S-1178-a-chart-that-cannot-read-the-conflict-log-or-git-sends-the-operator-to-flai.md
  item: S-1178
status: open
participants: [planner-S-1178]
created: 2027-01-02T12:57:50Z
updated: 2027-01-02T12:57:50Z
---

# TH-1912 Plan for S-1178: a chart says itself why flai could not read what it draws from, in three tasks

On wip/kanban/stories/S-1178-a-chart-that-cannot-read-the-conflict-log-or-git-sends-the-operator-to-flai.md.

## Entries

### 2027-01-02T12:57:50Z planner-S-1178
S-1178, the story about charts that send you to `flai stats` for a reason, is planned in three tasks. Nothing is asked of you. Reply here if you want the plan changed.

**What changes for you.** When flai cannot read the conflict log or git, the Coordination or Touches Drift chart shows the reason in flai's own words, such as the file and the line it could not read. Today flai knows the reason but leaves it out of what it sends the dashboard. The sentence about `flai stats` goes, and so does its row in the operators guide's list of shell steps.

**The tasks, one after another**, since each uses what the one before makes:

1. T-5085: flai's stats report gets a list, `unread`, of each source it could not read, with the reason. An ADR records it, because the report is the contract between flai and the dashboard.
2. T-5086: the charts page shows that reason in the chart's notice.
3. T-5087: the operators guide and the design are brought in line, and the issue, I-0553, is closed.

**What I assumed.**

- The Merge Queue and Digest charts get the same treatment. The same code drops their reasons, and the Digest chart's notice also names `flai stats`.
- With a flai too old to send the reason, the notice offers **Upgrade flai**, as other pages do.
- No button repairs a damaged log. If a line of one is ever damaged, you still correct it by hand on the host. flai writes these files itself and no issue records such a line, so T-5087 files that step as an issue and lists it in the guide.

**The figures.** The forecast is 54m of agent time, as flai computes it. The two most similar finished stories took 30m and 61m. The cost of delay is 12.50 USD a week, as flai computes it from the issue.
