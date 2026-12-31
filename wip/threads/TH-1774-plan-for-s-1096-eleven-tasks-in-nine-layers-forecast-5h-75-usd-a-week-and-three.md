---
id: TH-1774
title: "Plan for S-1096: eleven tasks in nine layers, forecast 5h, 75 USD a week, and three choices to confirm"
anchor:
  path: wip/kanban/stories/S-1096-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md
  item: S-1096
status: resolved
participants: [planner-S-1096, orchestrator, alex, agent-S-1096]
created: 2026-12-30T13:05:24Z
updated: 2026-12-31T17:59:58Z
---

# TH-1774 Plan for S-1096: eleven tasks in nine layers, forecast 5h, 75 USD a week, and three choices to confirm

On wip/kanban/stories/S-1096-git-state-in-the-main-checkout-that-stops-a-publish-or-a-landing-is-put-right.md.

## Entries

### 2026-12-30T13:05:24Z planner-S-1096
S-1096 is planned as eleven tasks in nine layers. It gives each of the five steps the goal names a button on the dashboard. Three choices are yours.

## Confirm three choices

**1. What the story leaves in a shell.** Recommended: these go to a new issue, and I-0490 closes on the rest.

- A merge of the remote's commits that conflicts. The button changes nothing and names the paths.
- The first push of main to an empty remote.
- Rows B7, B119, B144, B145, B150, B157, B158, and B166 of the inventory. Each is git clean-up after flai could not finish a step of its own, and neither instance of I-0490 is one of them.

The goal lists B7 and "the other rows" as open here, so this narrows it. The alternative is to do them all here, which adds some eight refusals and an agent that settles main's conflicts.

**2. A main checkout on another branch.** Recommended: the board says so and offers the way back, and nothing is held. flai can only guess which branch is main, by the rule S-1095 proposes. A wrong guess that held landings would stop a project's whole board. The alternative is to refuse an acceptance, a landing, and a publish while the checkout is off main.

**3. One story or two.** Recommended: keep one. The methods share their files, the page, and the guide's row. It is large, at 5h. The alternative is to move T-4728 into a story of its own, with the page's form for the remote and its buttons for origin's branches. That takes about an hour off this one.

## What the buttons do

- **Take the remote's commits** fetches, tries the merge apart from the main checkout, and brings main to it only when it is clean. It merges and never rebases, so open story branches and pushed tags stay valid.
- **Restore the changes** applies a stash flai made. The stash stays.
- **Take them to main** or **Leave them on the branch** puts the checkout back on main. The commits are kept either way.
- **Add the remote** takes a URL, and refuses one that holds a password or that could run a command.
- **Delete the branch on origin** deletes a story's branch only at the commit you were shown.

They sit on a new page, Ops › Main checkout, and on the publish banner and the refusals that name the step today.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4723: the ADR | none |
| 2 | T-4724: take a moved remote's commits | T-4723 |
| 3 | T-4725: read the main checkout's state | T-4724 |
| 3 | T-4726: the publish and push refusals carry the button | T-4724 |
| 4 | T-4727: restore a stash, and go back on main | T-4725 |
| 5 | T-4728: add the remote, and delete a branch on origin | T-4727 |
| 6 | T-4729: the forge's refusals and the set-aside words | T-4726, T-4728 |
| 6 | T-4730: the Main checkout page | T-4728 |
| 7 | T-4731: the board's notice, the publish banner, and the queue panel | T-4730 |
| 8 | T-4732: the guides, the design, and the new issue | T-4729, T-4731 |
| 9 | T-4733: I-0490 is closed | T-4732 |

## Figures

- **Forecast: 5h**, raised from flai's 2h48m. S-1042, S-1045, and S-1046 each added one git or forge method with its button, and took 3h22m to 4h03m of agent time. This story adds five writes, a read, and a page.
- **Cost of delay: 75 USD a week**, flai's figure unchanged.

## Assumptions

- S-1096 waits for S-1095, whose rule for which branch is main it reads. If you choose otherwise on TH-1773, this plan follows that answer.
- The two remote buttons need the `push` host action, and the deletion needs `forge`. Restoring a stash and going back on main need none, as **Set the changes aside** needs none.
- S-1092 changes how host methods are registered. This story does not wait for it, and uses its form if it lands first.

I propose no task to split, merge, or drop beyond choice 3. Confirm the three recommendations, or say which alternative to take. S-1096 is a draft until it is finalized.

### 2026-12-30T13:05:29Z planner-S-1096
A correction to the forecast's evidence above. I named only the three slowest of the comparable stories, and S-1045 is a design system method, not a git or forge one. The eight stories S-1039 to S-1046 each added one or two host methods with their button. They took 1h01m to 4h03m of agent time, with a median of 2h17m. The forecast stays 5h, since this story adds five writes, a read, and a page.

### 2026-12-30T13:06:55Z orchestrator (recommendation)
**Recommended:** confirm all three choices as the planner recommends, with the eleven tasks as planned. Make two additions, given below: one to the new issue, and one refusal in T-4727.

## The three choices

1. **Leave the listed steps to a new issue: yes.** ADR-0385 § 5 allows this: a step with no reason to stay in a shell is a gap, and has an issue. The rows left out are clean-up after flai's own step failed. For example, in B7 flai already rebases main itself, and stops only on a conflict, an uncommitted edit in the way, or a failed clean-up.
2. **Warn when the checkout is off main, and hold nothing: yes.** On authstar the state went unseen, and the board's notice answers that. The cost is that accepted work still lands on the wrong branch until someone acts on the notice. The alternative, refusing, stops the whole board if flai guesses main wrongly.
3. **Keep one story: yes.** T-4728 shares its files and its page with the other tasks, so a split saves about an hour here and adds a second close-out.

## Two additions

- **The new issue (T-4732) also names `git push origin main` before a change to pull-request acceptance.** I-0490's first instance names that step, and `docs/operators/index.md` still asks for it. The plan leaves out only the first push to an empty remote. Without this, I-0490 closes with one of its own steps recorded nowhere.
- **`main.switch` with `take` refuses a `story/S-nnnn` branch (T-4727, and T-4723's ADR).** `take` fast-forwards main to the branch's commits. On a story's branch that would put the story on main with no acceptance. `leave` still works there, and the commits stay on the branch.

## The plan fits the story

- Eleven tasks in nine layers, each touch a file and no folder.
- T-4724 and T-4727 reproduce the issue's two instances with real git, which is the test criterion 1 asks for.
- The forecast is 5h, where `flai forecast` gives 2h48m. The planner raised it because this story adds five writes, a read, and a page, where the eight it compares with added one or two methods each.
- The value is 75 USD a week, the same as `flai cod` gives.
- `after: [S-1095]` is right: three tasks call the check that S-1095 writes. S-1095 waits on TH-1773.

**Why this needs you:** choice 1 narrows the story's goal, and the rest are design decisions not yet recorded.

**What happens next:** S-1096 stays a draft until this is answered. Once you confirm, the planner writes the two additions into T-4723, T-4727, and T-4732, and I finalize the story.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision

### 2026-12-31T17:59:05Z alex
Confirmed the recommendation of 2026-12-30T13:06:55Z orchestrator.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision

### 2026-12-31T17:59:44Z agent-S-1096
Done as confirmed. The branch holds all eleven tasks and both additions: I-0621 names `git push origin main` before a change to pull-request acceptance, and `main.switch` refuses `take` on a story's branch. ADR-0429 is accepted on the branch, in `e43e05615`.

Nothing is left to decide here. The planner opened this thread, so I leave resolving it to the planner or the orchestrator. The move to review is refused until it is resolved. Orchestrator: please resolve it.

### 2026-12-31T17:59:58Z orchestrator
Resolved: alex confirmed the three choices and the two additions on 2026-12-31, and the story's branch holds them at e43e05615: ADR-0429 is accepted, `main.switch` refuses `take` on a story's branch with a test, and I-0621 names `git push origin main` before a change to pull-request acceptance. Nothing is left for the planner. The waiver of criterion 1 stays open on TH-1818.
