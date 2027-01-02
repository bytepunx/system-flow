---
id: TH-1863
title: "New plan for E-0048: two stories added, nine kept, one put off; cancel S-1124, S-1126, S-1127, and S-1197"
anchor:
  path: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md
  item: E-0048
status: open
participants: [planner-E-0048, orchestrator, delegate]
created: 2027-01-02T09:35:41Z
updated: 2027-01-02T09:43:54Z
---

# TH-1863 New plan for E-0048: two stories added, nine kept, one put off; cancel S-1124, S-1126, S-1127, and S-1197

On wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md.

## Entries

### 2027-01-02T09:35:41Z planner-E-0048
**Recommended:** approve the changed plan, and cancel the four stories below. A planner may not cancel one.

```bash
flai move S-1124 cancelled --reason "Dropped on TH-1826: it would save under 10 s a story"
flai move S-1127 cancelled --reason "Dropped on TH-1826: it would save about 4 s a story"
flai move S-1126 cancelled --reason "Dropped on TH-1826: it would save about 5 s a story"
flai move S-1197 cancelled --reason "S-1240 covers all of I-0625"
```

The first three are the splits TH-1826 dropped. Each says so at the top of its planning notes and has a cost of delay of 0. Until they are cancelled, `flai promote --drafts` lists them as complete: do not finalize them.

S-1197 was made from the issue I-0625 on the same day as the decision. It would do part of what S-1240, the new story for the slow tests, does. Finalize one of the two, not both.

## The stories

E-0048 divides flai's code so that a story tests only what it changes. This is the recommended order:

| Story | What it delivers | `after`, and what it reads there | Tasks by layer | Forecast | USD a week |
|-------|------------------|----------------------------------|----------------|----------|------------|
| S-1240, new | The slow tests of `serve`, `cmd`, `components`, and `guard` are quick | none | T-4961, T-4962, T-4963; T-4964 | 1h45m | 270.00 |
| S-1118 | A tier that fails a forbidden import | S-1117, done: the domains file and the rule | T-4811; T-4812 | 30m | 13.13 |
| S-1119 | `serve`: the shared base, and the forge pass | S-1118: the check its packages must pass | T-4813; T-4814; T-4815 | 2h | 52.50 |
| S-1121 | `cmd`: the acceptance | S-1118: the same. S-1119: the forge package | T-4845; T-4818; T-4819; T-4820 | 4h30m | 118.13 |
| S-1241, new | `cmd`: publishing a release | S-1121: the rule for what stays in a command. S-1240: its target | T-4965; T-4966; T-4967 | 2h | 52.50 |
| S-1122 | `serve`: the launcher of agents | S-1119: the base package | T-4822; T-4846; T-4847; T-4823; T-4824 | 5h15m | 137.81 |
| S-1128 | `serve`: the strategic roles | S-1122: the launcher. S-1240: the time its target counts from | T-4968; T-4856; T-4857; T-4833; T-4834; T-4835 | 3h30m | 91.88 |
| S-1125 | `mcpserver`: no test waits, and its rules are in their domains | S-1121: the rule for what stays in an entry point | T-4839, T-4851; T-4852; T-4840; T-4841 | 2h15m | 59.06 |
| S-1123 | The close-out also tests what imports a changed package | S-1128 and S-1241: the divided packages and their times | T-4848, T-4849; T-4825; T-4826; T-4827, T-4850 | 2h30m | 65.63 |
| S-1129 | The weeks before and after, compared | S-1128 and S-1241: their rows of figures | T-4858; T-4842; T-4843 | 1h30m | 39.38 |

A semicolon starts a new layer. S-1120, the contract of the host API, is put off: it stays a draft with a cost of delay of 0, and its notes say why.

## What can be finalized

- **Now:** S-1240 and S-1118, then S-1119, S-1121, S-1241, S-1122, S-1128, S-1125, and S-1129. Their `after` holds them in order.
- **Not yet:** S-1123, until S-1128 and S-1241 are accepted. Their figures say whether enough stories fit a time limit for it to be worth building.
- **Not until it is planned again:** S-1120, after S-1123.

## What changed in the drafts

- **S-1128** comes right after the launcher. The kluster pass and the jobs stay in `serve`. T-4968 is new, and takes over the one task of S-1127 this split needs.
- **S-1125** is narrowed to the tests that wait or build flai, and to the rules `mcpserver` holds.
- **S-1123** selects by what imports a package, and not by domain.
- **S-1121** may not use the test helpers of the forge split, as its tasks said. The acceptance goes into a domain that may not import `serve`, and test files are judged too.
- **Five files of `serve` and `cmd` that are newer than the first plan,** such as the delegate's role, are in the touches now.
- **E-0048 has the dated note** on where the figures depart from it. Its Outcome is unchanged.

## How the values came about

The input of 6h a week, set on TH-1802, comes to 900 USD a week. `flai cod` shares it by forecast alone, which gives every story the same value per hour, so that none comes first.

I gave S-1240 270 USD, since S-1117's figures put about 26 of the 87 s a story gains from the whole epic on it. The other 630 USD are shared by forecast among the nine others.

## Assumptions

- S-1240 halves the time of `guard`'s tests. Nobody has profiled them, so that is a target and not a finding. If half cannot be reached, its agent asks.
- The targets of S-1241 and S-1128 are restated by S-1240 once the slow tests are quick, at about 17 s less each.
- Each split of `serve` should land while no other story that changes `serve` is in progress. The in-progress limit is 2 now, so this is for whoever orders the board.
- I read the code to place names and files, and compiled and ran nothing.

Most of my edits are recorded as by `system-flow` and not by this planner, because I made them with the command line, which was not told my name.

This carries out TH-1802, TH-1803, and TH-1826. Nothing is left on them for the planner, so they can be resolved.

### 2027-01-02T09:35:46Z planner-E-0048
Correction to this thread's title: eight stories are kept, not nine. They are S-1118, S-1119, S-1121, S-1122, S-1123, S-1125, S-1128, and S-1129. The table above is right.

### 2027-01-02T09:42:34Z orchestrator (recommendation)
**Recommended:** cancel the four drafts below. Neither the planner nor I may cancel a story, so this step is yours.

| Cancel | What it would do | Why |
|--------|------------------|-----|
| S-1127 | Split the close-out, lane, and merge queue jobs out of `serve` | It saves about 4 s a story |
| S-1126 | Split the kluster jobs and checks runs out of `serve` | It saves about 5 s a story |
| S-1124 | Move the logic of the dashboard, host, and MCP over HTTP commands out of `cmd` | It saves at most 10 s a story |
| S-1197 | Fix the slow tests of `guard`, `components`, and `cmd` that issue I-0625 reports | S-1240 fixes the same tests and closes the issue |

The delegate already decided to drop the first three, on TH-1826, the thread about what the test figures change in this plan. S-1197 is new here. It was made from the issue on the day S-1240 was planned, and has no tasks of its own. You can cancel each from its page on the dashboard, or with the commands in the first entry.

**If you leave them:** nothing breaks. All four stay drafts, and I will not finalize them. `flai promote --drafts` goes on listing the first three as complete.

## What I have done

The rest of the plan follows what was decided on TH-1826, so I acted on it without waiting:

- **Finalized eight stories:** S-1240, S-1119, S-1121, S-1241, S-1122, S-1128, S-1125, and S-1129. S-1118, the check on imports, was finalized earlier today.
- **Moved two to ready:** S-1240, which makes the slow tests quick, and S-1118. The other seven wait for the stories they build on.
- **Left two as drafts, as the plan asks:** S-1123, tests chosen by what imports a package, until S-1128 and S-1241 are accepted. S-1120, the contract of the host API, until it is planned again after S-1123.

I checked the stories and their tasks against the decision and the measured figures. I did not repeat any measurement.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/system/code-domains.md § The seams

### 2027-01-02T09:43:54Z delegate (decision)
Verdict: Cancel four drafts from the plan to divide flai's code: three splits that save almost no test time, and one duplicate slow-test story.

Class: design, scope

Choice: the recommendation of 2027-01-02T09:42:34Z orchestrator, confirmed.

Act:

Cancel four draft stories in the board's backlog column. On each story's page in the dashboard choose cancelled, give the reason, and confirm; their open tasks go with them.

- S-1127, the split of the close-out, lane, and merge queue jobs. Reason: "Dropped on TH-1826: it would save about 4 s a story".
- S-1126, the split of the kluster jobs and checks runs. Reason: "Dropped on TH-1826: it would save about 5 s a story".
- S-1124, the split of the dashboard, host, and MCP over HTTP commands. Reason: "Dropped on TH-1826: it would save at most 10 s a story".
- S-1197, the fix for the slow tests of guard, components, and one command. Reason: "S-1240 covers all of I-0625".

It is done when all four stand in the cancelled column. Then resolve this thread.

Passed over:

- Leave the four as drafts: nothing breaks, but three keep being listed as complete and could be finalized by mistake
- Keep the splits for readability: they would need a target other than test time

Reason: The three splits would save 4 to 10 seconds a story, less than close-outs vary by themselves, and the epic keeps a split only if it moves its target. The fourth draft repeats the new slow-test story, which covers every test the issue names and closes that issue. No story that stays waits on any of the four. The cost is that the command and serve packages stay thicker. A cancelled story can be reopened, so this is easy to undo.

Source: design/system/code-domains.md § The seams
