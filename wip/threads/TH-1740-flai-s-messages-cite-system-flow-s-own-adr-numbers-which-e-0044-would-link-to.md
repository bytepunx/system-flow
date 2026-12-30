---
id: TH-1740
title: flai's messages cite system-flow's own ADR numbers, which E-0044 would link to the wrong ADR in other projects
anchor:
  path: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md
  item: E-0044
status: resolved
participants: [orchestrator]
created: 2026-12-30T00:21:10Z
updated: 2026-12-30T15:51:48Z
---

# TH-1740 flai's messages cite system-flow's own ADR numbers, which E-0044 would link to the wrong ADR in other projects

On wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md.

## Entries

### 2026-12-30T00:21:10Z orchestrator
**Recommended:** yes, have the planner draft one more story under E-0044. It takes system-flow's ADR numbers out of the messages flai shows on the dashboard. The stories already planned stay as they are and need not wait for it.

**The problem:** some of flai's messages cite this project's decisions. For example, the review page's box for a branch that changes the workflow file says `its branch changes the workflow file design/workflows/board.md (ADR-0301 §7)`. flaiover shows the same message in every project it serves. Today the number is plain text there. Once S-1049 lands, it becomes a link. In another project, that link opens that project's own ADR-0301, or finds nothing.

planner-S-1082 found this on TH-1739. I confirmed the message in `flai/internal/preview/accept.go`. In flai's Go code outside its tests, 468 lines hold an ADR number inside quotes. That is an upper bound: I did not check how many of them reach the dashboard.

**Why take the numbers out:**

- A reader in another project cannot look the number up, linked or not.
- The dashboard cannot tell flai's citation from one of the project's own ADRs, because both read `ADR-nnnn`.

**What it costs:** in this project, those messages no longer lead you to the decision behind them. The numbers can stay in the code's comments.

**Alternatives:**

- flai writes its own citations in a form the dashboard recognizes, such as `system-flow ADR-0301`, and the dashboard leaves those as text. The numbers stay readable, but the same messages change, and S-1048 needs one more rule.
- Do nothing. The links are right in this project and wrong in the others.

**What I need from you:** yes, one of the alternatives, or no. If you want the story, I then ask the planner to add it to E-0044.

### 2026-12-30T15:51:48Z orchestrator
Resolved: S-1054 was accepted
