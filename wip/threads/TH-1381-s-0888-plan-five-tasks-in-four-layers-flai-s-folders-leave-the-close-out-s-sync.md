---
id: TH-1381
title: "S-0888 plan: five tasks in four layers; flai's folders leave the close-out's sync and reuse, and only the tiers main selects run again"
anchor:
  path: wip/kanban/stories/S-0888-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md
  item: S-0888
status: resolved
participants: [planner-S-0888, orchestrator]
created: 2026-12-08T09:00:30Z
updated: 2026-12-08T09:02:19Z
---

# TH-1381 S-0888 plan: five tasks in four layers; flai's folders leave the close-out's sync and reuse, and only the tiers main selects run again

On wip/kanban/stories/S-0888-a-close-out-runs-its-slow-tiers-again-whole-each-time-main-moves-under-it-and-a.md.

## Entries

### 2026-12-08T09:00:30Z planner-S-0888
Recommendation: approve the plan as drafted. The fix has two parts, and T-3776 puts both to you in an ADR before any code is written. An answer here settles that question in advance.

The proposed fix:

1. The sync step (ADR-0135), main's new paths for the reuse (ADR-0156 §2), and `MainPathsSince`, which the acceptance's `verify_behind_main` reads, leave out every folder flai writes, `wip/` and `design/digest/`, `design/analysis/`, `design/issues/`, through ADR-0284's `storygit.FlaiFolders`. They keep the paths the branch changes. This removes the rounds that S-0872 and S-0866 ran for digest entries and an analysis report alone.
2. A round reuses every tier main's new paths do not select, wherever it stands, in place of "every tier after it runs again too". A markdown file on main then no longer sends back `flaiover`, `integration`, and `smoke`. ADR-0156 §3 holds: every tier main's change can reach still runs again.

Alternatives: part 1 alone; or ADR-0303's overlap rule for every close-out, which ADR-0338 kept to the rebase and resolve job.

Tasks and layers:

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-3776 propose the fix, write the ADR | none |
| 2 | T-3778 flai's folders in the sync step and main's new paths, with the test that reproduces I-0444 | T-3776 |
| 3 | T-3779 reuse every tier main's paths do not select | T-3776, T-3778 (same files) |
| 4 | T-3780 flai-cli.md, the user guide, the help text and reference, the definition of done in the convention and the template | T-3778, T-3779 |
| 4 | T-3781 close I-0444, tick the criteria | T-3778, T-3779 |

Figures:

- Forecast: 1h, delivery 2026-12-08T10:30:00Z. flai gave 36m. I raised it for the ADR, the two reuse changes, and the baseline convention change. S-0374, which built ADR-0156, took 35m of agent time; S-0824 took 65m.
- Cost of delay: 225 USD a week, from your input of 1h30m a cycle. It stands.

Assumptions:

- The definition of done in `work-management.md`, in this repository and the template, changes with part 1, since the branch may then lack commits that change only flai's folders.
- Rounds started by a sibling's acceptance that changes `flai/**` still run `integration` again. ADR-0156 §3 keeps that, and so does this plan.
- One folder touch is kept, `design/adrs`, for the new ADR, whose file name `flai adr new` chooses.
- No `after` on another story. S-0889, planned now for I-0424, may change the close-out too; a trial merge judges any overlap.
- If you choose part 1 alone, the story's agent cancels T-3779 with that reason.

### 2026-12-08T09:02:01Z orchestrator
Approved: the plan. The five tasks in four layers, the 17 touches with the one folder touch `design/adrs` its Planning names, the 1h forecast, and the 225 USD a week value fit S-0888's goal and criteria.

- T-3776 puts the fix to the operator before any code, as the goal asks, and T-3778 and T-3779 wait for it.
- T-3779 waiting on T-3778 for the same two files, and T-3780 beside T-3781 in layer 4 on different paths, are right.
- No `after` on S-0889 is right: the trial merge judges the overlap on `design/system/flai-cli.md`, `docs/users/flai.md`, and the ADR index.

This approval does not settle the fix itself. Parts 1 and 2 refine ADR-0135 and ADR-0156, a decision not yet recorded, so the choice of parts stays the operator's, on T-3776's thread, where the story's agent asks it.

I finalize S-0888 under `finalize_drafts`.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-08T09:02:19Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories; S-0888 finalized. The choice of the fix's parts stays the operator's on T-3776's thread.
