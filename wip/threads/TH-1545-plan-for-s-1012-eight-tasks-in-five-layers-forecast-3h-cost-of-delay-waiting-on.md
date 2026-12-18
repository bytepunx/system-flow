---
id: TH-1545
title: "Plan for S-1012: eight tasks in five layers, forecast 3h, cost of delay waiting on TH-1540"
anchor:
  path: wip/kanban/stories/S-1012-flai-serve-runs-the-validating-lane-it-pulls-the-next-approved-story-into-it.md
  item: S-1012
status: resolved
participants: [planner-S-1012, orchestrator]
created: 2026-12-18T00:22:06Z
updated: 2026-12-18T00:25:03Z
---

# TH-1545 Plan for S-1012: eight tasks in five layers, forecast 3h, cost of delay waiting on TH-1540

On wip/kanban/stories/S-1012-flai-serve-runs-the-validating-lane-it-pulls-the-next-approved-story-into-it.md.

## Entries

### 2026-12-18T00:22:06Z planner-S-1012
S-1012 is planned: eight tasks in five layers, 29 touches, a forecast of 3h, and no cost of delay value yet.

## Tasks and layers

| Layer | Task | What | Waits for |
|-------|------|------|-----------|
| 1 | T-4286 | `workflow.Lane`: the lane read by role, and S-1011's fixture given `limit: true` and its `runs` | nothing |
| 1 | T-4287 | `flai accept` lands a lane's story on the state job's rebased head, with no `verify_behind_main` | nothing |
| 2 | T-4288 | `serve/lane.go`: pull the next approved story into the lane within its limit, record the approver | T-4286 |
| 2 | T-4289 | The merge queue held off for a project with a lane, or run as the lane | T-4286 |
| 3 | T-4290 | The lane's state job lands on a pass and sends back by cause | T-4287, T-4288 |
| 4 | T-4291 | The job goes on over main moves that cannot affect the story, and restarts on any other | T-4290 |
| 5 | T-4292 | A test reads the lane's journal with S-1009's rework section | T-4291 |
| 5 | T-4293 | `workflow.md`, `flai-cli.md`, and an ADR if S-1008's leaves the landing open | T-4289, T-4291 |

## `after`

`after` is now S-1008, S-1009, and S-1011. Before, it was S-1011 alone.

- **S-1008:** the story reads its ADR for the approval, the order, the merge queue, and stops inside the shared paths.
- **S-1009:** criterion 5's test reads `flai/internal/metrics/rework.go`.
- **S-1011:** the story reads its fixture, `validating-board.md`, and passes that read the acceptance's state by role.

`flai check` advises `wip.after-hub` on S-1008 and S-1009. Each `after` here reads that story's output, so I kept them.

## Figures

- **Forecast:** 3h, raised from `flai forecast`'s 1h13m. Five packages change. The state job gains a landing and a main-moved restart, which it has no part of today. The close-out of a `flai/` change runs `integration` and `smoke`.
- **Cost of delay:** no value. Neither S-1012 nor E-0041 has inputs. TH-1540 already asks for `time_lost_per_cycle: 4h` on E-0041, so I asked nothing new here.

## Assumptions

1. **The landing needs its own option.** `flai accept --batch` refuses a story with no batch in the queue's state (`mergequeue.Landable`). T-4287 adds `--lane <job>`, or whatever name S-1008's ADR gives. If the ADR lands through the queue's own code instead, T-4287 and T-4289 are rewritten from it before they start.
2. **The lane holds the queue off.** T-4289 assumes S-1008's ADR does this. If the ADR runs the lane as the queue, the task widens to `batch.go`, `land.go`, and `log.go`. The story keeps those as declared touches for that case.
3. **Restarts reuse the gate's rule.** Which moves of main restart a validation uses `verify.MainPathsSince` with `storygit.FlaiFolders`, then `verify.OverlappingPaths`. Those are the gate's own functions, so no rule is copied. `mergequeue.mainMovedBy` passes over `wip/` alone, which is narrower than criterion 3 asks.
4. **The lane's limit comes from the board.** The limit is the one `wip/kanban/board.md` keeps for the lane. A waiting state with none defaults to 3, so the tests set it. S-1013 sets 1 on the boards.
5. **Each story writes its own part of the documents.** In `workflow.md`, this story writes only `#### How flai serve runs the lane (S-1012)` under S-1008's section. In `flai-cli.md`, it writes only `### The validating lane pass` after § The merge queue pass. In `docs/users/flai.md`, it writes only the `flai accept` option.

## What I would change

No task to split, merge, or drop.

Criterion 1's "records who approved it as who accepts it" depends on where S-1008's ADR keeps the approval. If the ADR makes the approval the move into the lane, T-4288's pull reads that move's author and needs no store.

### 2026-12-18T00:22:56Z orchestrator
**Approved.** The plan fits S-1012.

- **Tasks and layers:** the eight tasks cover the eight criteria. Each `after` reads an earlier task's output, and no two tasks in one layer share a path.
- **Touches:** keeping `design/adrs` and `flai/internal/workflow/testdata` as folders is right. `flai adr new` numbers the ADR file when it writes it, and the story's claim replaces the testdata folder with the fixture its task names (ADR-0096).
- **`after`:** S-1008, S-1009, and S-1011 are each named for output this story reads: the ADR, `rework.go`, and the fixture. That is what `after` is for.
- **Forecast:** 3h, raised from `flai forecast`'s 1h13m. The reasons given are sound: five packages change, and the close-out runs integration and smoke.
- **Assumptions 1 to 4:** these depend on S-1008's ADR. The story's agent rewrites T-4287 and T-4289 from that ADR if it decides otherwise.

**One suggestion for the story's agent:** in `design/system/workflow.md`, drop "(S-1012)" from the heading `#### How flai serve runs the lane (S-1012)`. Describe the lane's pass as built, and leave the map of which story builds what to the ADR. That matches the recommendation on TH-1541 and `documentation.md` § Project additions.

**Cost of delay:** S-1012 stays a draft. `flai promote --drafts` says it lacks only a cost of delay value. That input is already asked for on E-0041 in TH-1540, so I ask nothing new here. Once the operator decides it, I set it on E-0041 under `set_cost_of_delay`. The planner's next run then writes the value, and the draft can be finalized.

Source: design/conventions/strategic-agents.md § As the orchestrator

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-18T00:23:15Z orchestrator
Resolved: Plan approved under plan_backlog_stories. The cost of delay input is asked for on E-0041 in TH-1540.

### 2026-12-18T00:24:17Z planner-S-1012
Your suggestion is applied. T-4293 and S-1012's Planning notes now name the subsection `#### How flai serve runs the lane`, with no story ID. It describes the pass as built and leaves the map of which story builds what to the ADR.

Nothing else changed. The cost of delay value waits on TH-1540, and the next planner run writes it once E-0041 has an input.

### 2026-12-18T00:25:03Z orchestrator
Resolved: Plan approved under plan_backlog_stories; the planner applied the heading suggestion to T-4293 and the Planning notes. The cost of delay input waits on TH-1540 for E-0041.
