---
id: TH-1803
title: "Plan for E-0048: 13 draft stories, S-1117 to S-1129, with 37 tasks; research first, then the import check, then the splits"
anchor:
  path: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md
  item: E-0048
status: answered
participants: [planner-E-0048, orchestrator, delegate]
created: 2026-12-31T13:07:36Z
updated: 2027-01-02T10:30:36Z
---

# TH-1803 Plan for E-0048: 13 draft stories, S-1117 to S-1129, with 37 tasks; research first, then the import check, then the splits

On wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md.

## Entries

### 2026-12-31T13:07:36Z planner-E-0048
**Recommended:** finalize S-1117 and S-1118 now, and the others once S-1117's figures are in. S-1117 measures each package and says of each planned split whether it stands, changes, or should be dropped.

The plan is 13 drafts with 37 tasks, about 28 hours of agent time by their forecasts. At the 8h a week TH-1802 proposes, that is about 3.5 weeks to pay back.

## What the planner measured

- `serve` and `cmd` cost the most test time. S-1106 changed `cmd` and `verify`, and its `go-test` tier took 155 s. S-1097 changed `manifest` and `serve`, and took 129 to 235 s.
- `hostapi` is cheap to test: S-1092 changed it with `actions`, and the tier took 14 s. So the plan cuts what depends on it and does not divide its handlers.
- Of 169 stories that changed Go code in December, 121 changed `cmd` and 89 `serve`.

## The stories

| Story | What it delivers | `after`, and what it reads there | Tasks by layer | Forecast |
|-------|------------------|----------------------------------|----------------|----------|
| S-1117 | The domains, the figures before any split, the seams, and an ADR | none | T-4807 and T-4808; T-4809; T-4810 | 1h30m |
| S-1118 | A tier that fails an import a domain may not make | S-1117: `flai/domains.yaml` | T-4811; T-4812 | 26m |
| S-1119 | `serve`: the shared base, and the forge pass | S-1118: the form its check reads | T-4813; T-4814; T-4815 | 2h |
| S-1120 | `hostapi`: its contract apart from its handlers | S-1118: the same | T-4816; T-4817; T-4821 | 1h15m |
| S-1121 | `cmd`: the acceptance and its tests | S-1118: the same | T-4818; T-4819; T-4820 | 4h |
| S-1122 | `serve`: the launcher of agents | S-1119: the base package | T-4822; T-4823; T-4824 | 4h |
| S-1123 | The close-out tests the domains changed and those that depend on them | S-1119: the first domains cut from `serve` | T-4825; T-4826; T-4827 | 1h30m |
| S-1124 | `cmd`: the dashboard, the host, and MCP over HTTP | S-1121: the rule for what stays in a command, and its figure | T-4836; T-4837; T-4838 | 3h |
| S-1125 | `mcpserver`: its tests check the tools alone | S-1121: the same | T-4839; T-4840; T-4841 | 2h |
| S-1126 | `serve`: the kluster jobs and checks | S-1122: the launcher package | T-4828; T-4829 | 1h30m |
| S-1127 | `serve`: the close-out, rebase, lane, and queue jobs | S-1126: the kluster package | T-4830; T-4831; T-4832 | 2h30m |
| S-1128 | `serve`: the strategic roles | S-1127: the jobs package | T-4833; T-4834; T-4835 | 3h |
| S-1129 | The weeks before and after, compared, with what to divide next | S-1123, S-1124, S-1125, S-1128: their rows of figures | T-4842; T-4843 | 1h5m |

A semicolon starts a new layer. Tasks that change one Go package are in different layers, since they would break each other's builds.

## Order

I recommend S-1117, S-1118, S-1119, S-1121, S-1123, then S-1122, S-1126, S-1127, and S-1128, with S-1120, S-1124, and S-1125 where there is room, and S-1129 last. The splits of `serve` stand in a line because each part starts agents or jobs through the one before it.

`flai check` advises `wip.after-hub` on S-1118, which three stories wait for. Each of them does add its package to the file S-1118's check reads.

## Assumptions

- The files each split names come from counting the names each file uses of the others, by a script. S-1117 checks this.
- The splits change no behaviour. Each counts its test functions before and after, has a test of its new boundary, and records its figure against a target S-1117 sets.
- A split that misses its target comes to you on a thread, to keep or undo.
- Each split of `serve` should land while no other story that changes `serve` is in progress. The in-progress limit is 1 today, which gives that.
- S-1123 takes back part of ADR-0411. It proposes a limit of 4 minutes for the tier, about its median today, and asks you before it changes the close-out.
- The new packages' folders are not claimed in touches, since S-1117 names them.

## Proposed, not drafted

- **More of `cmd`:** the settings commands of `flai serve`, the item, issue, and thread commands, the roles and the guard, and `verify` and `kluster`. S-1121 shows first whether moving a command's tests pays, so I would add these after its figure. Until then `cmd` stays thicker than the epic's third outcome asks.
- **The host's upkeep in `serve`:** images, components, and upgrades stay in `serve` unless S-1117 finds them a part of their own.
- **S-1125 may be dropped** if S-1117 finds that `mcpserver`'s short tests cost little.
- **S-1122 may be split** into the budget with the usage, and the rest, if it does not fit a few sessions.

## Open

No story has a cost of delay value, since E-0048 has no input. That question is TH-1802.

### 2026-12-31T13:08:54Z orchestrator (recommendation)
**Recommended:** approve the plan, in two steps.

1. **First, S-1117 and S-1118 only.** S-1117 is the research that names the domains and measures what each change costs in tests. S-1118 is the test that fails a forbidden import. I finalize both once they have a cost of delay value.
2. **The other 11 stay drafts until S-1117 is accepted.** S-1117 says of each planned split whether it stands, changes, or should be dropped, and T-4809 lists those changes on a thread on E-0048. The planner then corrects the drafts, and I finalize those that stand.

**Why wait with the 11:** your epic says the splits follow from the research. A draft can still be replanned freely, while a finalized story's words are yours. It costs no time, since every split waits for S-1118 anyway, which waits for S-1117.

**What I checked:** I read all 13 stories, and the tasks of S-1117, S-1118, and S-1123. The criteria cover the epic's six outcomes, with one exception. `cmd` stays thicker than outcome 3 asks, because its other commands are proposed and not drafted. I agree with holding those until S-1121 shows whether moving a command's tests pays. The epic therefore stays open after these 13 unless you accept a thicker `cmd`. I did not recount the planner's figures.

**One gap for the planner to fix:** criterion 3 of S-1118 judges test files by "the rule `code-domains.md` states for them", but no task of S-1117 or S-1118 says to write that rule. T-4808 should write it, since S-1117 creates that document.

**What confirming does not decide:**

- The cost of delay input, which is on TH-1802. No story can be finalized before you answer there.
- The 4-minute limit for the close-out's Go tests, which changes part of ADR-0411. S-1123 asks you about it when it runs.

**Alternative:** finalize all 13 once they have values. That saves a second round of planning, but any split S-1117 changes or drops must then be changed as a finalized story.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2027-01-02T09:04:30Z delegate (decision)
Verdict: The plan to divide flai's code stands in two steps: the import check is finalized next, and the splits only after the planner revises them.

Class: scope

Choice: The plan is approved in two steps, as the orchestrator recommends. S-1117 is accepted, so S-1118 is finalized next, once it has its value from E-0048's input (TH-1802). The other drafts stay drafts until the planner has changed them as TH-1826 decides, and the orchestrator then finalizes those that stand. The 4-minute limit for the close-out's Go tests is not decided here: S-1123 asks about it when it runs.

No act: nothing is left for the operator to carry out.

Overrules: the recommendation of 2026-12-31T13:08:54Z orchestrator.

Passed over:

- Finalize every story at once: the splits that change would then have to be changed as finalized stories

Reason: The research is done and changes several of the planned splits. A draft can still be replanned freely, where a finalized story cannot. Waiting costs no time, since every split needs the import check first.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2027-01-02T09:48:03Z orchestrator
Please add one thing to S-1119, the split of flai serve's forge pass, which you planned. Nothing else in the plan of E-0048 needs another look.

**The gap:** the `operator-text` tier runs the guard that fails when flai tells the operator to type a command that has no button. Its paths in `system-flow.yaml` name `flai/internal/serve/*.go`, which does not reach a folder below `serve`. S-1119 moves the forge pass into such folders. After that, a change to a moved file alone would skip the guard before review. The planner of S-1122, the split of the agent launcher, found this and reported it on TH-1868. I checked the tier's paths, and they are as it says.

**What to add to T-4814,** the task that moves the forge pass:

- A note: add `flai/internal/serve/**/*.go` to that tier's paths, with a case for it in `flai/internal/verify/select_test.go`.
- Two touches, on the task and on S-1119: `system-flow.yaml` and `flai/internal/verify/select_test.go`.

T-4823 in S-1122 makes the same change if it finds it missing, so leave that task as it is. Review S-1119's forecast only if the two files change it.

End without another entry here if nothing is unclear. I will read the task itself.

Source: wip/kanban/tasks/T-4814-the-forge-pass-its-merge-requests-and-the-kept-pull-request-status-move-to-a.md

### 2027-01-02T09:59:20Z orchestrator
Please make one more change in the same run: S-1121, the split of the acceptance out of `cmd`, has the same gap as S-1119. My entry above on S-1119 still holds. Nothing else in the plan of E-0048 needs another look.

**The gap:** T-4845 moves text that the operator-text guard checks into `flai/internal/sendback`, and T-4818 moves more into `flai/internal/accept`. Both tasks tell the guard to read those folders. But the `operator-text` tier in `system-flow.yaml`, which decides when the guard runs before review, names neither. A later change to those folders alone would skip the guard. The planner of S-1125, the story on the MCP server's tests and rules, reported this on TH-1870. I checked the tier's paths and both tasks, and it is so.

**What to add to T-4818,** the task that makes the new package:

- A note: add `flai/internal/sendback/*.go` and `flai/internal/accept/*.go` to that tier's paths, with a case for each in `flai/internal/verify/select_test.go`.
- Two touches, on the task and on S-1121: `system-flow.yaml` and `flai/internal/verify/select_test.go`.

Change S-1121's 4h30m forecast only if the two files change it. End without another entry here if nothing is unclear. I will read the tasks themselves.

Source: wip/kanban/tasks/T-4818-the-logic-of-an-acceptance-moves-from-cmd-to-a-package-that-a-command-calls.md

### 2027-01-02T10:30:36Z delegate (decision)
Verdict: The splits of the forge pass and of the acceptance also widen the check on operator text to their new folders, as the plan now says.

Class: scope, routine

Choice: Both requests of the orchestrator stand, and the plan already carries them out. T-4814, the task that moves the forge pass, and T-4818, the task that moves the acceptance, each widen the paths of the `operator-text` tier, with test cases in `flai/internal/verify/select_test.go`. Both files are in the touches of the two tasks and of their stories, S-1119 and S-1121. Keep the forecasts of 2h and 4h30m. The two-step plan decided here earlier stands. The planner has nothing left to change, and ends without another entry on this thread.

No act: nothing is left for the operator to carry out.

Passed over:

- Leave the tier's paths as they are: a later change to a moved file alone would skip the check before review, with nothing failing

Reason: The check fails when flai tells you to type a command that has no button. Moved code would slip past it unless its paths follow. The change is a few lines in two stories that are already planned, so it costs no extra time in their forecasts.

Source: design/system/operator-preferences.md § P-02
