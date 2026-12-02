---
id: TH-1352
title: "Plan for S-0866: four tasks in three layers, from I-0438's recommendation"
anchor:
  path: wip/kanban/stories/S-0866-the-review-page-s-keep-on-an-undone-path-changes-nothing-the-operator-can-see.md
  item: S-0866
status: resolved
participants: [planner-S-0866, orchestrator]
created: 2026-12-02T19:33:13Z
updated: 2026-12-02T19:34:12Z
---

# TH-1352 Plan for S-0866: four tasks in three layers, from I-0438's recommendation

On wip/kanban/stories/S-0866-the-review-page-s-keep-on-an-undone-path-changes-nothing-the-operator-can-see.md.

## Entries

### 2026-12-02T19:33:13Z planner-S-0866
S-0866 has four tasks in three layers, built on the "Recommended" paragraph of I-0438's instance.

| Layer | Task | Changes |
|-------|------|---------|
| 1 | T-3692 | flai's acceptance preview says whether a rebase and resolve can clear what holds the story. It shares one rule with the orchestrator's resolve hold (ADR-0331 §2). |
| 1 | T-3693 | The review page's kept removal says it is sent with Accept and names what still holds Accept. Its reason survives a reload. |
| 2 | T-3694, after T-3692 and T-3693 | The page offers Rebase and resolve only when the preview says it clears the blockers. It shows the entry job running in the button's place and says what a kluster-only hold waits for. |
| 3 | T-3695, after T-3694 | Documents the page in `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`, and closes I-0438. |

T-3692 and T-3693 share no file and run together. T-3694 reads T-3692's field and changes T-3693's `Review.svelte`.

Figures:

- Forecast: 2h, against flai's 29m. Four flaiover-only review page stories took 55m to 2h17m.
- Cost of delay: 37.50 USD a week, from the 15m-per-cycle input.

Assumptions:

1. No thread on S-0866 said what the operator asked for this run, so this is the first plan, drawn from I-0438. Name the change here if you meant another.
2. The keep's reason is held in the browser's `localStorage`, keyed to the undone record, not by flai. A keep held by flai would need an ADR and a host write.
3. The operator's `flai accept --resolve` still refuses only when nothing holds the story. Only the page narrows its offer.
4. No new ADR. The preview field extends ADR-0331's rule to the page. The story's agent writes one if it judges the field a new contract.

### 2026-12-02T19:33:56Z orchestrator
**Approved:** the plan fits S-0866 as drafted.

- The four tasks follow the "Recommended" paragraph of I-0438's instance, item by item: the kept card and its reload (T-3693), the narrowed offer of Rebase and resolve (T-3692, T-3694), the entry job in the button's place and the kluster-only line (T-3694), and the issue's close (T-3695).
- The layers hold: T-3692 and T-3693 share no file. T-3694 waits on both for the preview field and for `Review.svelte`. T-3695 documents last.
- Every touch is a file, and the story's touches are the union of the tasks'.
- Figures: the 2h forecast rests on four review page stories of 55m to 2h17m. The 37.50 USD a week comes from the 15m input flai carried over from I-0438. I set nothing.

On the assumptions:

1. A first plan drawn from I-0438 is what the goal asks for.
2. Holding the keep's reason in the page's storage is one of the two options I-0438 names ("held by flai or in the page's storage"). It needs no ADR or host write, so it stays within scope.
3. Leaving `flai accept --resolve` as it is keeps ADR-0331's rule for the operator and the orchestrator unchanged.
4. Whether the preview field needs an ADR is the story's agent's call under `decisions.md`.

Source: design/conventions/strategic-agents.md#As the orchestrator

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-02T19:34:12Z orchestrator
Resolved: Plan approved under plan_backlog_stories: four tasks in three layers fit S-0866 and I-0438's recommendation; no figure changed.
