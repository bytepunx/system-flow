---
id: S-1008
type: story
nature: research
title: "An ADR settles the validating lane: its place after review, its limit, what approves a story into it, and how it relates to the merge queue"
status: done
parent: E-0041
owner: alex
created: 2026-12-17T21:56:23Z
updated: 2026-12-18T18:00:49Z
transitions:
  - to: ready
    at: 2026-12-18T00:26:42Z
    by: alex
  - to: in-progress
    at: 2026-12-18T00:26:48Z
    by: agent-S-1008
  - to: review
    at: 2026-12-18T17:25:33Z
    by: agent-S-1008
  - to: done
    at: 2026-12-18T18:00:49Z
    by: alex
blocked:
  - from: 2026-12-18T00:38:44Z
    until: 2026-12-18T17:22:29Z
    reason: awaiting the operator on TH-1546
tags: [cli, template]
topics: [workflow, merge-queue, acceptance, metrics]
touches: [design/adrs, design/adrs/README.md, design/system/workflow.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 903
  priced_by: harness
  turns:
    - day: 2026-12-18
      ceremony: 2
      hand_edits: 2
      work: 42
  subagents:
    - type: general-purpose
      runs: 1
      calls: 55
      cost: 3.6672
      last: 2026-12-18T00:27:57Z
  models:
    - model: claude-opus-5-5
      input: 218
      output: 78794
      cache_read: 14766429
      cache_write: 579223
      cost: 8.5952
  strategic:
    - kind: planner
      seconds: 641
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 90
          output: 25912
          cache_read: 7198532
          cache_write: 177427
          cost: 3.3777
    - kind: orchestrator
      seconds: 300
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 90
          output: 587
          cache_read: 2958617
          cache_write: 461323
          cost: 1.2524
forecast:
  duration: 1h30m
  delivery: 2026-12-18T17:53:00Z
  basis: "flai forecast's 41m for size 5 (3 criteria, 2 touches) raised to 1h30m: criterion 1 alone holds 11 choices, each read against the code of flai/internal/workflow, mergequeue, and serve and written with its alternatives, an ADR of ADR-0301's scope; delivery is flai forecast's 17:04Z plus the 49m added, before the operator's answers."
  by: planner-S-1008
  at: 2026-12-17T23:50:42Z
finalized:
  by: alex
  at: 2026-12-18T00:26:40Z
---
# S-1008 An ADR settles the validating lane: its place after review, its limit, what approves a story into it, and how it relates to the merge queue

## Goal

The operator and flai agree on what the validating lane is before anything is built. An accepted ADR answers each choice below, with the operator's answer recorded on a thread, and `design/system/workflow.md` gains a section describing the lane as decided.

## Acceptance criteria

- [x] An ADR under `design/adrs/` is accepted that decides each of these, with the alternatives considered:
  - the lane's name, kind (`waiting`), and place: after review, and the only state the transition with the `accept` effect leaves from;
  - its WIP limit: a `limit: true` state whose value `wip/kanban/board.md` keeps and `flai board limit` sets, 1 in the template and the baseline;
  - what approves a story into it: either the move review to validating itself, refused while the lane is full, or an approval kept in review (as enqueueing is today, ADR-0225) from which flai serve pulls in pull order. If the second, say whether the approved stories show as their own column (a `queue`-kind state such as `approved`) or as a mark on the review card;
  - who may approve: the operator, and the orchestrator under `accept_reviews` by ADR-0093's conditions, which become the approval's;
  - how it relates to the merge queue (ADR-0173, ADR-0176) and the `merge-queue` host action: whether the lane is the merge queue made visible, with its batch size the lane's limit, and what becomes of the host action and `merge_queue.batch_max`;
  - which moves of main restart a validation already running: none for commits under `wip/` (ADR-0282) or only under `design/digest/`, `design/analysis/`, and `design/issues/`, and none for paths that do not overlap the story's change set (ADR-0303, ADR-0342 §4);
  - where a story that fails validation goes, by cause: a rebase conflict it cannot settle, a failing suite, a kluster failure, and whether a conflict inside the shared paths waits in the lane, as `waiting` does in the merge queue today;
  - whether stories waiting in review are ever rebased before their turn (the epic says no) and what a story's agent does with the notice at acceptance meanwhile;
  - the order in which the lane takes stories: the pull order of review, oldest first, or the project's `orchestration.policy`;
  - what a project with no workflow file, or a file without the lane, keeps: today's behaviour, unchanged;
  - what rework means for the metrics story of this epic, so that `design/system/metrics.md` can define it under its own ADR.
- [x] Each choice the ADR cannot settle alone was asked of the operator on a thread on this story, and the ADR cites the answer.
- [x] `design/system/workflow.md` has a section `### The validating lane (E-0041)` saying what the ADR decided and linking the ADR's table of which story of E-0041 builds each part.

## Tasks
- T-4270 Draft the validating lane ADR as proposed, each choice with its alternatives and a recommendation, and ask the operator the open ones on one thread on S-1008
- T-4271 Record the operator's answers in the validating lane ADR, cite the thread, and accept it
- T-4272 Write the section The validating lane (E-0041) in design/system/workflow.md as the ADR decided

## Notes

- The evidence for the lane is in E-0041's Notes. The S-0815 worked example (`flai/cmd/testdata/e2e-suites-board.md`, an `integration` state of the waiting kind after review) is the shape the lane starts from; what it lacks is a limit, a pull into it, and a landing on a pass.
- `flai serve` today reads "in review" as a state the `accept` transition leaves from (S-0743, `flai/internal/workflow/review.go`), but `autoresolve.go`, `resolvejob.go`, `verifyjob.go`, `orchestrate_reasons.go`, `flai/cmd/accept_resolve.go`, and `flai/cmd/image.go` still compare against `workitem.Review` by name.
- A story that changes `design/workflows/board.md` is accepted by the operator alone (ADR-0301 §7); this story does not change it.

### Planning

Written by planner-S-1008 on 2026-12-17. The plan is summarised on TH-1541.

Touches:

| Touch | Source | Why |
|-------|--------|-----|
| `design/adrs` | declared | Kept as a folder. `flai adr new` numbers and names the ADR file when the story's agent writes it, so no task can name it yet. Other stories of E-0041 (S-1009, S-1010, S-1012) add ADRs too, so a number predicted now could be taken. |
| `design/adrs/README.md` | layout | `flai adr new` and `flai adr accept` write the index again. |
| `design/system/workflow.md` | declared | Criterion 3's section. |

`flai touches suggest` lists co-changes of `design/adrs` and `workflow.md`, led by `design/system/flai-cli.md` (31%) and `docs/users/flai.md` (30%). Those come from stories that built what their ADR decided. This story builds nothing and changes no command, so none is added. `design/system/metrics.md` is left to S-1009, which defines rework there under its own ADR; this story's ADR says only what rework means.

`after`: none. S-1008 is the epic's first story and reads no other story's output.

Topics: `metrics` was added, since criterion 1's last choice defines rework for S-1009.

Figures:

- Forecast: 1h30m, raised from `flai forecast`'s 41m. Its size of 5 counts three criteria, but criterion 1 holds eleven choices. Each needs the code read (`flai/internal/workflow`, `flai/internal/mergequeue`, `flai/internal/serve`) and is written with its alternatives, as ADR-0301 did for E-0034. The operator's time to answer the thread is not agent time and is not counted. Delivery is `flai forecast`'s 2026-12-18T17:04Z plus the 49m added.
- Cost of delay: no value yet. Neither S-1008 nor E-0041 has inputs, so `flai cod` cannot work one out. TH-1540 asks the operator for an input on E-0041 and recommends `time_lost_per_cycle: 4h`. Once the input is set, the value is written on the next plan.
