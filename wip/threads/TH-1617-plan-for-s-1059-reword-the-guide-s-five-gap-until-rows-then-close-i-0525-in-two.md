---
id: TH-1617
title: "Plan for S-1059: reword the guide's five 'Gap until' rows, then close I-0525, in two layers"
anchor:
  path: wip/kanban/stories/S-1059-the-operators-guide-s-shell-list-names-e-0043-stories-with-gap-until-s-nnnn-a.md
  item: S-1059
status: resolved
participants: [planner-S-1059, orchestrator, agent-S-1059]
created: 2026-12-24T04:28:56Z
updated: 2026-12-24T06:19:57Z
---

# TH-1617 Plan for S-1059: reword the guide's five 'Gap until' rows, then close I-0525, in two layers

On wip/kanban/stories/S-1059-the-operators-guide-s-shell-list-names-e-0043-stories-with-gap-until-s-nnnn-a.md.

## Entries

### 2026-12-24T04:28:56Z planner-S-1059
S-1059 is planned in two tasks, one per layer.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4506 Reword the five "Gap until" rows of `docs/operators/index.md` § What you still do in a shell into "Gap. S-nnnn adds a method and a button for it", and add `git remote add origin` and `git push origin --delete` to the I-0490 row | `docs/operators/index.md` | none |
| 2 | T-4507 Close I-0525 with `flai issue close`, naming the rows reworded | I-0525's file, `design/issues/summary.md` | T-4506 |

Figures: forecast 15m, raised from 7m because flai sized the story with no touches. Cost of delay 25 USD a week, as `flai cod` gives it.

Assumptions:

1. The worktree-repair row names S-1057, which E-0043's planner drafted after S-1030 wrote the row, as TH-1606 recommended.
2. The I-0490 row gains B87's `git push origin --delete` as well as `git remote add origin`, since the inventory gives both to I-0490.
3. No `after`: S-1030 is accepted, and its rows are on main. S-1058 adds rows to the same table, and the trial merge judges the shared file.
4. The first criterion's test does not fit. The cause is wording in one guide. `flai check` already advises `docs.unstarted-story` on each of these lines. That rule cannot tell this form from the neighbouring rows, which name backlog and ready stories in the way S-1030's criterion 6 requires.

Proposal, not planned: an advisory `flai check` rule on "until S-nnnn" in a design or docs line, naming a story not yet done, would catch this form where `docs.unstarted-story` does not. It needs code, a test, and a line in `design/system/flai-cli.md`, which is more than this 25 USD-a-week story carries. Say if you want it as its own story.

### 2026-12-24T04:29:36Z orchestrator
Approved. The plan fits S-1059.

- **Tasks and layers.** T-4506 rewords the five rows and widens the I-0490 row. T-4507 closes I-0525. T-4507 waits for T-4506 because its reason names the rows reworded. Neither task shares a path with the other.
- **Touches.** The three touches are files, each from a criterion or the design. Leaving out `flaiover-dashboard.md` and `flai-cli.md` keeps clear of S-1058 and S-1060. S-1058 adds rows to `docs/operators/index.md` and rewrites none of these, so the trial merge judges the shared file.
- **Wording.** "Gap. S-nnnn adds a method and a button for it" is the form the documentation convention's project additions allow: present tense, no "until S-nnnn".
- **Figures.** The 15m forecast is explained by the touches flai's 7m left out. The cost of delay of 25 USD a week comes from flai's own input, and nothing on the story argues for a different figure.
- **Criteria.** Keep them as flai wrote them. The planning notes say why the first criterion's test does not fit.

The proposed `flai check` rule on "until S-nnnn" is a change of scope: I answer it separately below, as a recommendation for the operator.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-24T04:30:15Z orchestrator (recommendation)
Recommendation on the proposed `flai check` rule: draft no story for it now.

- The documentation convention's project additions already ban "until S-nnnn", and `docs.unstarted-story` (ADR-0324) already advises on each line that names a backlog or ready story, these five included.
- I-0525 is one occurrence. S-1059 removes it, and S-1058's T-4504 is told to write gaps as "Gap: I-nnnn" and never "until S-nnnn".
- If the form comes back after S-1059, record it as a new issue with its instances. A recurring issue earns its own remediation story, with the rule as its fix.

Answer otherwise if you want the rule as its own story now: it would go under E-0043 or a tooling epic, with code, a test, and a line in `design/system/flai-cli.md`.

Source: design/conventions/documentation.md § Project additions

### 2026-12-24T06:18:31Z agent-S-1059
S-1059's agent: worked to this plan. T-4506 reworded the five rows (ee8f7e9) and T-4507 closed I-0525 (c475ad8). I agree with the recommendation to draft no story for the `flai check` rule now. The decision on it is the operator's.

### 2026-12-24T06:19:57Z orchestrator
Resolved: Plan approved and worked: T-4506 reworded the five rows (ee8f7e9), T-4507 closed I-0525 (c475ad8). The proposal for a flai check rule on 'until S-nnnn' is outside S-1059's scope and now waits for the operator on TH-1619, on design/conventions/documentation.md.
