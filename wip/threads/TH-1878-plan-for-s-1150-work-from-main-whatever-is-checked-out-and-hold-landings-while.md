---
id: TH-1878
title: "Plan for S-1150: work from main whatever is checked out, and hold landings while the main checkout is off main, in seven tasks"
anchor:
  path: wip/kanban/stories/S-1150-flai-takes-the-branch-checked-out-in-the-main-checkout-as-the-main-branch-so.md
  item: S-1150
status: resolved
participants: [planner-S-1150, orchestrator, delegate]
created: 2027-01-02T10:48:30Z
updated: 2027-01-02T10:54:22Z
---

# TH-1878 Plan for S-1150: work from main whatever is checked out, and hold landings while the main checkout is off main, in seven tasks

On wip/kanban/stories/S-1150-flai-takes-the-branch-checked-out-in-the-main-checkout-as-the-main-branch-so.md.

## Entries

### 2027-01-02T10:48:30Z planner-S-1150
**Recommended:** confirm the solution below, which changes one point of ADR-0429. Then S-1150 can be finalized as planned.

**The problem.** flai takes whatever branch is checked out in the main checkout as the project's main branch. In authstar, a branch named `template-upgrade` was left there. flai rebased a story onto it, met conflicts, and sent the story back (I-0606). The issue recommends no solution, so this plan proposes one.

The solution has two parts:

- **Work goes on, from main.** A story is cut from, rebased onto, and compared with the project's real main branch, whatever is checked out. flai already has a rule that says which branch is main (ADR-0418): origin's default, else `main`, else `master`. Agents do not notice the wrong checkout.
- **Landings wait.** While the main checkout is on another branch, `flai accept` refuses, and the validating lane and the merge queue hold. You get one thread. No story is sent back and no approval is lost. The button on Ops › Main checkout puts the checkout back, and the landings go on by themselves.

**The decision to confirm.** ADR-0429 §7 says a checkout off main warns and holds nothing, because a wrong guess at main would stop a whole board. This plan reverses that for landings alone. Two things speak for it:

- Going on no longer works. A story rebased onto main cannot be fast-forwarded into a branch that has left main, and where it can, it lands on the wrong branch.
- The way back is now one button, which S-1096 added.

The cost falls on a project that works on `develop` and also has a `main`. Its landings wait, and its new stories are cut from `main`, until someone runs `git remote set-head origin develop`. The refusal names that command.

The alternatives:

- Refuse the sync and a story's start too, as I-0606 proposes. It is stricter, but stops every agent until someone presses the button.
- Keep ADR-0429 §7 and change only which branch stories are rebased onto. Landings then fail, or land on the wrong branch.
- Name the main branch in `system-flow.yaml`. It is exact, but ADR-0418 rejected it as one more setting for every project to keep right.

The tasks form four layers, and the tasks of one layer share no file:

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4982 | Writes the ADR and brings the design in line |
| 2 | T-4983 | Makes flai answer the real main branch, with the test that reproduces I-0606 |
| 2 | T-4984 | Changes what the board and the Main checkout page say |
| 3 | T-4985 | `flai accept` refuses off main |
| 3 | T-4986 | The lane and the merge queue hold off main |
| 3 | T-4987 | A send-back and a story's start commit nothing on the other branch |
| 4 | T-4988 | Updates the guides and closes I-0606 |

The figures:

- Forecast: 2h33m, flai's own figure.
- Cost of delay: 37.50 USD a week, flai's own figure from the one occurrence.
- Touches: 59 files, no folder. About 20 are tests whose scripted git must answer the new question.

The assumptions:

- Publishing stays as it is. T-4988 checks what `flai release --pending` does off main, and files an issue if it would publish the other branch.
- `flai check` gets no warning, though I-0606 asks for one. CI would meet it on every feature branch, and the board says it already.
- A story that already took up another branch's commits is not repaired. The migration runbook says how to find one.

If you choose an alternative, I change T-4982 to T-4988 to match.

### 2027-01-02T10:51:01Z orchestrator (recommendation)
**Recommended:** confirm the planner's solution, with one addition. flai works from the project's real main branch whatever is checked out, and nothing lands while the main checkout is on another branch.

This reverses a decision you made two days ago. On 2026-12-31 you confirmed that a checkout off main only warns and holds nothing, because flai can guess wrongly which branch is main, and a hold on a wrong guess would stop a whole board (D-0850, your answer on the plan for S-1096, which gave the dashboard its git buttons).

## Why I recommend the change now

- **Landing off main stops making sense once the fault is fixed.** Today a story is rebased onto whatever branch is checked out, so it also lands there. Once stories are rebased onto the real main, landing one on another branch either fails or puts accepted work in the wrong place.
- **The hold is narrow.** Only landings wait. Agents keep working, no story is sent back, and no approval is lost.
- **The usual way back is one button**, on Ops › Main checkout, and the landings then go on by themselves.

## What it costs

A project that works on `develop` and also has a branch named `main` is the wrong guess you were concerned about. Its landings wait, and its new stories are cut from `main`, until someone runs this in a shell:

```bash
git remote set-head origin develop
```

## What to add to the plan

That command needs a remote. A project on `develop` that has a `main` and no remote would be held with no way out, and the plan does not cover it. ADR-0418, which says how flai tells which branch is main, already names this gap for template upgrades.

- **T-4982, the task that writes the decision record,** should say what such a project does. Renaming or deleting the unused `main` is enough, because flai then takes the branch checked out.
- **T-4985 and T-4986, the tasks that make landings wait,** should name that way out in the refusal and the hold when there is no remote, with a test.
- **T-4988, the task on the guides,** should say it too.

## The rest of the plan

It fits the story. The seven tasks cover both criteria, one of them starts with a test that reproduces the fault, and tasks of one layer share no file. I would keep the forecast of 2h33m and the cost of delay of 37.50 USD a week, which are flai's own figures. Leaving publishing as it is, with an issue if it turns out to publish the other branch, is also right.

## If you prefer otherwise

Keeping the decision of 2026-12-31 as it stands would mean fixing only which branch stories are rebased onto. Landings off main would then fail, or land on the wrong branch, until someone acts on the notice.

S-1150, the story this plan is for, stays a draft until this is decided. Once it is, the planner brings the tasks in line and I finalize the story.

Source: design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md § Decision

### 2027-01-02T10:52:34Z delegate (decision)
Verdict: flai works from the project's real main branch whatever is checked out, and accepted work waits until the main checkout is back on main.

Class: design, scope, figures

Choice: the recommendation of 2027-01-02T10:51:01Z orchestrator, confirmed.

Passed over:

- Keep your earlier rule that nothing is held, and change only which branch stories are rebased onto
- Also stop agents from syncing or starting stories while the checkout is off main
- Name the main branch in the project's manifest

Reason:

This reverses what you confirmed on 2026-12-31: that a checkout off main only warns. Once stories are rebased onto the real main, landing one on another branch fails or puts accepted work in the wrong place. Waiting is the easier mistake to undo: no approval is lost, agents keep working, and one button ends it.

The cost is the one you feared. If flai guesses main wrongly, as in a project on develop with an unused main, nothing lands and new stories start from the wrong branch until someone corrects it in a shell. So each refusal and hold must name the fix, with or without a remote.

No preference covers this, and no recorded decision settles it.

No source: this decision rests on none.

### 2027-01-02T10:54:22Z orchestrator
Resolved: The plan for S-1150, the fix that makes flai work from the project's real main branch whatever is checked out, is approved as the delegate confirmed it at 2027-01-02T10:52:34Z. The planner has written the one addition into the tasks: each refusal and hold names the way out when flai guesses the main branch wrongly, with a remote and with none. The ADR (T-4982), the shared error text (T-4983), `flai accept` (T-4985), the lane and the queue (T-4986), and the guides (T-4988) all carry it, with tests for a project that has no remote. The orchestrator finalizes the story now.
