---
id: TH-1875
title: "Plan for S-1147: the close-out commits before its tiers run, in five tasks"
anchor:
  path: wip/kanban/stories/S-1147-the-close-out-commits-edits-made-while-its-tiers-ran-and-records-its-pass-at.md
  item: S-1147
status: resolved
participants: [planner-S-1147, orchestrator]
created: 2027-01-02T10:23:12Z
updated: 2027-01-02T10:24:46Z
---

# TH-1875 Plan for S-1147: the close-out commits before its tiers run, in five tasks

On wip/kanban/stories/S-1147-the-close-out-commits-edits-made-while-its-tiers-ran-and-records-its-pass-at.md.

## Entries

### 2027-01-02T10:23:12Z planner-S-1147
The plan for S-1147 has five tasks in three layers, and nothing in it waits for an answer. The story asks for a proposed solution before it is built, so here it is. Say so on this thread if you want another.

**The cause.** The close-out script commits everything outstanding after its tests have run, so an edit made meanwhile goes into that commit untested. flai serve then records the pass at that commit without checking what the commit holds.

**The proposed solution.**

- The close-out commits before the tests run. Afterwards it commits only the issue files it wrote itself.
- When anything else changed during the run, the close-out stops and names the files. `flai verify` checks this itself too, so a project with an older close-out script, or none, is covered.
- flai serve records a pass at a later commit only when that commit adds issue files alone.

**What changes for an agent.** An edit made during a close-out now stops it, and the whole run is repeated. Today the edit slips through. The conventions already forbid such edits.

**Tasks.**

| Layer | Task | What it does |
|---|---|---|
| 1 | T-4969 | The ADR and the design documents |
| 2 | T-4970 | `flai verify` gives no pass when its worktree changed during the run |
| 2 | T-4971 | Both close-out scripts, this repository's and the template's, commit first |
| 2 | T-4972 | flai serve's close-out of a container story does the same, and the record is kept under the new rule |
| 3 | T-4973 | The user guide, the conventions, and closing I-0519 |

The three tasks of layer 2 share no file, so they can run together.

**Figures.** The forecast is 1h18m and the cost of delay is 25 USD a week, both as flai works them out.

**Assumptions.**

- An edit made and taken back between two looks at the worktree is not caught. The ADR says so.
- The fix covers both the script and the record, though the issue asks for one or the other. Changing only the script would leave projects that still have the older one exposed.

### 2027-01-02T10:24:00Z orchestrator
Approved: the plan for S-1147, the fix for close-outs that commit untested edits, stands as written. Nothing needs to change.

- **Solution:** committing before the tests run, and giving no pass when the worktree changed meanwhile, removes the cause the issue describes. Covering the script, `flai verify`, and flai serve's record together is right, since a project may still have the older script.
- **Tasks:** the five tasks cover both criteria, and T-4970, T-4971, and T-4972 each ask for a test that fails on today's code. The three tasks of layer 2 share no file.
- **Figures:** the forecast of 1h18m and the value of 25 USD a week are flai's own.

The gap you name, an edit made and taken back between two looks, is acceptable as long as the ADR says so.

Source: design/issues/I-0519-the-close-out-commits-edits-made-while-its-tiers-ran-and-records-its-pass-at.md

### 2027-01-02T10:24:46Z orchestrator
Resolved: The plan for S-1147 is approved as written, in my reply of 2027-01-02T10:24:00Z, and nothing is left for the planner.
