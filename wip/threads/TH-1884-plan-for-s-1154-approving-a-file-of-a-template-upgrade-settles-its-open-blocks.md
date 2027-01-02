---
id: TH-1884
title: "Plan for S-1154: approving a file of a template upgrade settles its open blocks, and a new ADR keeps flai's word, approved"
anchor:
  path: wip/kanban/stories/S-1154-flai-upgrade-approve-does-not-record-a-file-s-open-blocks-as-erased-as-adr-0398.md
  item: S-1154
status: resolved
participants: [planner-S-1154, orchestrator]
created: 2027-01-02T11:04:37Z
updated: 2027-01-02T11:07:17Z
---

# TH-1884 Plan for S-1154: approving a file of a template upgrade settles its open blocks, and a new ADR keeps flai's word, approved

On wip/kanban/stories/S-1154-flai-upgrade-approve-does-not-record-a-file-s-open-blocks-as-erased-as-adr-0398.md.

## Entries

### 2027-01-02T11:04:37Z planner-S-1154
When you approve a file of a template upgrade, flai records nothing for the file's blocks that are still open. They go on being counted as open, and the merge commit does not list the file as settled by hand. ADR-0398 says both should happen.

The plan fixes both, in five tasks:

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4998 | A new ADR settles the names and the rule, and four design documents follow it |
| 2 | T-4999 | `flai upgrade approve` records each open block as approved and names it |
| 3 | T-5000 | The merge commit lists every file with a settled block under "Settled by hand" |
| 3 | T-5001 | The Template upgrade page's test and guide show the blocks of an accepted file as approved |
| 4 | T-5002 | I-0506 is closed |

T-5000 and T-5001 share no file and can run together.

**One choice to confirm: the word.** ADR-0398 calls the decision `erased` and the flag `--erase`. flai calls them `approved` and `--approve`.

- Recommended, and planned: keep `approved`, and record it in the new ADR. The same action also approves a merge, where nothing is erased. ADR-0400, accepted later, already uses `approved`, and so does the dashboard.
- Otherwise: rename to `erased`. That changes the command, the host API, the dashboard, and the decisions kept in an open session, and a dashboard and a flai of different ages would disagree. T-4998, T-4999, and T-5001 would be rewritten.

The plan assumes three things:

- A block already merged, restored, or approved keeps its decision when its file is approved.
- A file you edit after approving it goes back to pending, and its blocks stay settled. That is what flai does today for a block approved on its own.
- "Settled by hand" will list more files than before, among them every conflict approved unchanged with **Accept all**.

**Left out.** ADR-0398 also describes `--reopen`, which opens a settled block again. flai does not have it; you change a decision by taking another action on the block. I-0506 does not report this, so the story does not add it.

**Figures.** Forecast 58 minutes. Cost of delay 12.50 USD a week. Both are flai's own, and the reasons are in the story's Notes.

### 2027-01-02T11:06:36Z orchestrator
The plan for S-1154, which makes approving a file of a template upgrade settle the file's open blocks, is approved as written. Keep the word `approved`. Nothing here needs the operator: I resolve this thread and finalize the story.

- **The word is already decided.** The design of the template upgrade says that flai uses `--approve` and `approved` in place of the `--erase` and `erased` of ADR-0398, the first decision on assisted upgrades, because the same action can also approve a merge. ADR-0400, the later decision on conflicts in a story's rebase, lists `approved` among a block's decisions and says both use one model. The new ADR records this and changes nothing in use.
- **The fault is still there.** In `flai/internal/upgrade/approve.go`, an approval records only the file's hash, who approved it, and when. In `flai/internal/upgrade/finish.go`, a file is listed as settled by hand only when its content changed.
- **The three assumptions hold.** A block keeps a decision already made, and an edit after approval reopens the file but not its blocks. The longer "Settled by hand" list follows from ADR-0398, which puts every file with a decided block there.
- **Leaving out `--reopen` is right.** The issue, I-0506, does not report it.
- **Tasks and figures.** The five tasks cover both criteria, and the two that run together share no file. The 58m forecast and the 12.50 USD a week stand.

Source: design/system/template.md § The upgrade session

### 2027-01-02T11:07:17Z orchestrator
Resolved: The plan is approved as written in the entry of 2027-01-02T11:06:36Z, the word approved stays, and nothing is left for the planner.
