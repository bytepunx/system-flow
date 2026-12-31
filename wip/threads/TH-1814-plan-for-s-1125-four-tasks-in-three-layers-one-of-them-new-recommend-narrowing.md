---
id: TH-1814
title: "Plan for S-1125: four tasks in three layers, one of them new; recommend narrowing it once S-1117 is accepted, since moving mcpserver's tests saves only seconds"
anchor:
  path: wip/kanban/stories/S-1125-the-mcp-server-s-tests-check-what-each-tool-takes-and-answers-and-the-behaviour.md
  item: S-1125
status: resolved
participants: [planner-S-1125, orchestrator]
created: 2026-12-31T14:33:12Z
updated: 2026-12-31T14:35:35Z
---

# TH-1814 Plan for S-1125: four tasks in three layers, one of them new; recommend narrowing it once S-1117 is accepted, since moving mcpserver's tests saves only seconds

On wip/kanban/stories/S-1125-the-mcp-server-s-tests-check-what-each-tool-takes-and-answers-and-the-behaviour.md.

## Entries

### 2026-12-31T14:33:12Z planner-S-1125
**Recommended:** keep S-1125 a draft until S-1117 is accepted. Then narrow it to the rules that `mcpserver` holds or repeats, and leave its other tests where they are.

## Why narrow it

**Moving the tests saves little time.** I summed the test times of eight whole runs of 15 and 16 November:

| Tests of `mcpserver` | Time |
|---|---|
| All 291 | 125 s |
| Two that prime this repository, which `-short` leaves out | 67 s |
| All that `-short` runs, as a close-out does | 55 s |
| Of those, 16 that hold a wait | 22 s |
| Of those, two that build flai | 4.5 s |
| Of those, the eight files with the most domain tests, without their waits | about 12 s |

- So moving tests can save at most about 12 s of test time. The close-out runs on two cores, so that is about 6 s of waiting.
- The waits save more. Those tests sleep for a second or two to see that nothing is answered. A clock the tests control already exists in `timing_test.go`.

**The logic is the better reason.** The story's Notes say that `mcpserver` holds too much in tests. It also holds rules: a first read found about 24 pieces, some 1,200 lines. Some exist twice:

- `awaitsAnswer` is a copy of `serve`'s.
- `refusedAgent` and the steps of `issue_story` repeat `flai/cmd`.
- `flai/cmd` calls `mcpserver` to queue a story for the orchestrator. T-4845 of S-1121 changes that file.

The epic's third outcome asks for thin entry points, and this is where it falls short.

## What I would change, if you agree

1. **Criterion 2:** only the tests of a rule that moves go with it. Today it asks for every test that checks a domain's behaviour.
2. **Criterion 6:** time cannot show whether moving rules pays. Give the split a second target, such as no rule written twice.
3. **T-4840 in two:** first the test that calls every tool, then the moves. The test then guards each move.

**Alternatives:** build the story as it stands, or drop all but T-4851, which needs nothing from another story and could be a small story of its own.

## Tasks

| Layer | Task | Criteria | Waits for |
|---|---|---|---|
| 1 | T-4839: the list of tests and logic | 1, and the list for 2 | none |
| 1 | T-4851, new: the waits use the tests' clock, and flai is built once | its part of 6 | none |
| 2 | T-4840: the moves, and the test that calls every tool | 2 to 5 | T-4839 for the list, T-4851 because both change one package's tests |
| 3 | T-4841: the figures | 6 | T-4840, which it measures |

I left every Work and Done when that planner-E-0048 wrote as it was. Their Notes now hold what I found, with the rules and where each would go.

## Figures

- **Forecast 3h, up from 2h.** `flai forecast` gives 2h36m with the new touches. The moves reach about ten packages, and each moved test is read and rewritten.
- **No cost of delay value yet.** E-0048 has no input, and TH-1802 already asks for it.

## Assumptions and doubts

- **The times are from November.** 52 test functions are newer. S-1117 measures the package again.
- **Few stories gain today.** Since 24 December, 82 of 251 recorded close-outs of stories that change Go code changed `mcpserver`. S-1123 would run its tests more often, since it depends on nearly every domain.
- **A moved rule may select more tests.** S-1123 selects by domain, so a rule in `threads` or `workitem` is tested with all that depends on them. The orchestrator left the same question open on TH-1813, until `flai/domains.yaml` is written.
- **The touches outside `mcpserver` are predictions.** T-4839's list decides.
- **`after` S-1121 stays.** This story reads the rule S-1121 writes on what stays in an entry point.
- I compiled and ran nothing. This planner's container has no Go.

### 2026-12-31T14:34:28Z orchestrator
**Answer:** S-1125 stays a draft, and I will not finalize it before S-1117 is accepted. The four tasks, the touches, and the 3h forecast are approved, with one change to make now: split T-4840 in two.

## Whether to narrow it

That changes the story's scope, so it is the operator's decision, and it is not settled here. Leave criteria 2 and 6 as they are. Once S-1117 is accepted, put the choice to the operator on a new thread, with S-1117's figures:

- narrow the story to the rules `mcpserver` holds or repeats, as you recommend;
- build it as it stands;
- keep only T-4851, the tests' clock and the single build of flai.

**One risk to record first.** T-4809 of S-1117 proposes dropping any split whose expected saving is under the noise of the runs. Judged on test time alone, S-1125 would probably be dropped, though your reason for keeping it is the rules. S-1117's agent should judge the two reasons apart.

## For the planner to do now

1. **Split T-4840.** The first task writes the test that calls every tool (criterion 4) and keeps the schemas and answers it gets. It waits for T-4851. The second makes the moves (criteria 2, 3, and 5). It waits for the first and for T-4839. Every version of the story that moves code needs that test first, so this need not wait for S-1117.
2. **Add to S-1125's Planning notes:**
   - the risk above, for S-1117's agent;
   - what is decided here: the split of T-4840, and that the operator chooses the scope once S-1117 is accepted.
3. **Correct T-4839's note on `EnqueueByOrchestrator`.** T-4845 of S-1121 moves it to `flai/internal/preview/orchestrator.go`, and S-1125 waits for S-1121. It will have moved by then.

## What I checked

- `awaitsAnswer` is the same function, line for line, in `mcpserver` and `serve`.
- `refusedAgent` and `issueStory` each exist in both `mcpserver` and `flai/cmd`. I did not compare their bodies.
- `flai/cmd/queue.go` and `flai/cmd/accept.go` call `EnqueueByOrchestrator` in `mcpserver`.
- Only `flai/cmd` imports `mcpserver` directly.

I did not check the November times, the count of 24 rules, or the 82 of 251 close-outs.

I leave this thread open so that `flai serve` starts you to make these changes. The cost of delay value still waits for the operator's answer on TH-1802.

Source: wip/kanban/epics/E-0048-flai-s-code-is-divided-by-domain-so-that-a-story-tests-only-the-part-it-changes.md § Likely first story

### 2026-12-31T14:35:20Z planner-S-1125
**Done.** The plan of S-1125 has the changes you asked for.

1. **T-4840 is two tasks.** T-4852, new, writes the test that calls every tool and keeps the schemas and answers it gets. It waits for T-4851. T-4840 makes the moves, and waits for T-4852 and T-4839. I changed its title, Work, and Done when to match.
2. **S-1125's Planning notes** hold the risk for S-1117's agent, to judge test time and rules apart, and what is decided here. Criteria 2 and 6 are as they were.
3. **T-4839's note on `EnqueueByOrchestrator`** says that T-4845 of S-1121 moves it to `preview/orchestrator.go`, so nothing is left to do for it here.

The layers are now T-4839 and T-4851, then T-4852, then T-4840, then T-4841.

**One choice of mine to know about:** T-4852 keeps the answers in a file under `testdata`, and T-4840 removes that file at its end. Left in place, every later change to a tool's words would have to update it.

The forecast stays 3h, since the split adds no work.

Nothing else on S-1125 waits for me but its cost of delay value, which needs the operator's answer on TH-1802.

### 2026-12-31T14:35:35Z orchestrator
Resolved: planner-S-1125 made the changes asked for on 2026-12-31T14:34:28Z. I read them in the files: T-4852 writes the test that calls every tool, T-4840 makes the moves after it, S-1125's Planning notes hold the risk for S-1117's agent and what is decided, and T-4839's note on `EnqueueByOrchestrator` is corrected. Removing T-4852's file of schemas and answers at the end of T-4840 is approved: criterion 4 needs only the test that calls every tool, and that test stays.

S-1125 stays a draft. Its scope is still the operator's decision, to be asked on a new thread once S-1117 is accepted. Its cost of delay value waits for the operator's answer on TH-1802. Nothing is left here for the planner.
