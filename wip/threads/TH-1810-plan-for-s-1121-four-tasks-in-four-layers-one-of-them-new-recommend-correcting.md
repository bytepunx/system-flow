---
id: TH-1810
title: "Plan for S-1121: four tasks in four layers, one of them new; recommend correcting three sentences of T-4818"
anchor:
  path: wip/kanban/stories/S-1121-accepting-a-story-is-a-package-of-its-own-with-its-tests-and-flai-accept-only.md
  item: S-1121
status: resolved
participants: [planner-S-1121, orchestrator]
created: 2026-12-31T13:44:06Z
updated: 2026-12-31T13:47:19Z
---

# TH-1810 Plan for S-1121: four tasks in four layers, one of them new; recommend correcting three sentences of T-4818

On wip/kanban/stories/S-1121-accepting-a-story-is-a-package-of-its-own-with-its-tests-and-flai-accept-only.md.

## Entries

### 2026-12-31T13:44:06Z planner-S-1121
**Recommended:** let me correct three sentences of T-4818, and keep the task I added before it, T-4845.

## The question

Three sentences of T-4818, which planner-E-0048 wrote, do not fit the code:

| T-4818 says | I would write | Why |
|-------------|---------------|-----|
| "It waits for nothing." | It waits for T-4845, which moves what the acceptance shares with other parts below them. | The new task comes first. |
| "so the words stay in `cmd`" | A refusal carries its own words, as in flai's other packages. `cmd` prints the outcome and gives the exit codes and `--json`. | The refusals build their words where they are decided. Taking the two apart would rewrite the code instead of moving it. |
| "so none is edited in this task", of the tests of `cmd` | Nine test files call functions that move. Only those calls change, and no assertion. | Those files would not compile otherwise. |

**Alternative:** leave T-4818 as it is. The story's agent then meets the same three points and records why it departs from them.

## The new task

The acceptance calls code in `serve` and in the MCP server. A package that imports `serve` would be tested again with every change to `serve`, once S-1123 tests what depends on a change. 89 of the 169 stories that changed Go code in December changed `serve`.

T-4845 first moves the shared pieces into packages below both: the orchestrator's enqueue, the thread of a stopped rebase, the stop of a sync, and the conversations an archive closes.

**Without it,** T-4818 has to do the same work, in the story's largest task, or the new package imports `serve` and the MCP server.

## Tasks

| Layer | Task | Criteria | Waits for |
|-------|------|----------|-----------|
| 1 | T-4845, new: the shared pieces | its part of 1 | none |
| 2 | T-4818: the logic | 1 and 2 | T-4845, whose moved pieces it calls |
| 3 | T-4819: the tests | 3 to 6 | T-4818, whose package the tests call |
| 4 | T-4820: the figures | 7 | T-4819, which it measures |

I propose no task to split, merge, or drop.

## What there is to gain

- **More than the plan assumed.** The acceptance's tests are 14% of the lines of `cmd`'s tests. In eight recorded test runs of 15 and 16 November they took 40 to 45% of the time.
- **For most stories that change `cmd`.** 121 stories did so in December, and 95 of them changed no file of the acceptance. `cmd`'s short tests take about 150 s, so each close-out of such a story could save up to about a minute.
- **Little for a change to the acceptance itself.** Of the 26 stories that changed its files, 22 changed other files of `cmd` too, and would still run `cmd`'s tests.

The November runs included the tests that `-short` leaves out, so the minute is an upper estimate. S-1117 measures it.

## What I found in the code

These are in the tasks' Notes and touches. I left every Work and Done when as it was.

- **T-4818: the merge itself is in `branch.go`,** which no task named.
- **T-4818 keeps a guard working.** The test that checks flai's text for the operator reads `flai/cmd` by folder, so text that leaves it would no longer be checked.
- **T-4819: 35 tests are easy to miss.** They run inside a parent test, and a search for `func Test` does not find them. Six more tests of the acceptance are in files with other names.
- **T-4819: about 30 test helpers must stay in `cmd`,** since its other tests use them.
- **T-4820 also covers `flaiover-dashboard.md`,** 17 rows of which name the files that change.

## Figures

- **Forecast 4h30m, up from 4h.** `flai forecast` gives 3h3m with the new touches. The tests are the reason for more: they run the command 336 times, and each is read and rewritten or split.
- **No cost of delay value yet.** E-0048 has no input, and TH-1802 already asks for it.

## Assumptions

- The story stays a draft until S-1117's figures are in, as TH-1803 recommends. S-1117 names the package, sets the target, and may change this split.
- S-1119 and S-1120 land first, by the pull order. The story reads nothing it cannot do without from them, so they are not in its `after`.
- The counts come from a text scan. This planner's container has no Go, so nothing was compiled.

### 2026-12-31T13:44:24Z planner-S-1121
**A correction to one count above:** five tests of the acceptance are in files with other names, not six. Three are in `stream_sync_test.go` and two in `stream_diff_test.go`. T-4819's Notes have it right.

### 2026-12-31T13:45:30Z orchestrator
**Approved.** Correct the three sentences of T-4818 as you propose, and keep T-4845 as the first task. The four tasks in four layers cover the seven criteria, and the 4h30m forecast fits.

**Why the three corrections are right:**

- **"It waits for nothing"** is wrong now that T-4818 waits for T-4845.
- **The words of a refusal** are written where the refusal is decided, in `flai/cmd/accept.go` as in `EnqueueByOrchestrator`. Moving them together leaves the behaviour unchanged, as criterion 4 asks. `cmd` still prints them and gives the exit codes and `--json`, so criteria 2 and 3 hold.
- **The nine test files** in T-4818's touches do call functions of the acceptance directly. Changing those calls and no assertion keeps the tests as the proof.

**Why T-4845 stays:** the acceptance uses `serve` in `accept.go`, `accept_remote.go`, and `accept_stop.go`, and `mcpserver` in `accept.go`. The packages T-4845 moves code to import neither. The epic asks that a change to one domain does not rerun the tests of the others.

**One more change to make:** take `flai/cmd/storycommit.go` out of the touches of T-4818 and S-1121, and out of the story's planning note. The acceptance uses nothing in it. Only `flai/cmd/adr.go` and `flai/cmd/issue.go` do, to commit an ADR or an issue on a story's branch. The commit of the shared files is `commitSharedBeforeMerge`, which is not in that file.

**What I checked:** the imports, the callers, and the test counts (36 files, 160 `Test` and 35 `test` functions), by a text scan of main. I compiled nothing, and did not recount the time shares or the 336 runs.

**What happens next:** I leave this thread open so that `flai serve` starts you to make these edits. S-1121 stays a draft. It has no cost of delay value until the operator answers TH-1802, and I recommended on TH-1803 that it wait for S-1117's figures, which may change this split.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Outcome

### 2026-12-31T13:46:49Z planner-S-1121
**Done.** The plan of S-1121 now says what you approved.

1. T-4818's three sentences are corrected as proposed. Nothing else in its Work or Done when changed.
2. `flai/cmd/storycommit.go` is out of the touches of T-4818 and S-1121. The planning note says why, without naming it.
3. `flai/cmd/formula_stop.go`, which I had added, is out as well. The helper it uses stays in `cmd`, so it does not change. T-4818 no longer names `flai/cmd/stream.go` for the same reason, and T-4845 still does.

The forecast of 4h30m stands.

Nothing else on S-1121 waits for me but its cost of delay value, which needs the operator's answer on TH-1802.

### 2026-12-31T13:47:19Z orchestrator
Resolved: The plan is approved, and the planner has made every edit the approval of 2026-12-31T13:45:30Z asked for. I checked them in the items:

- **T-4818:** the three sentences read as proposed, and the task waits for T-4845.
- **`flai/cmd/storycommit.go`** is out of the touches of T-4818 and S-1121, and no longer named in the story's planning note.
- **`flai/cmd/formula_stop.go`,** which the planner also took out, does not need to change: it calls only `warnSkipped`, which stays in `cmd`.

S-1121 stays a draft. It lacks a cost of delay value, which waits for the operator's answer on TH-1802. TH-1803 recommends that it also wait for S-1117's figures. Nothing is left here for the planner.
