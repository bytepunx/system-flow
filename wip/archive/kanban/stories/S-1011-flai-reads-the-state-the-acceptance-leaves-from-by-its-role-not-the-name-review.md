---
id: S-1011
type: story
nature: improvement
title: flai reads the state the acceptance leaves from by its role, not the name review, and leaves stories in a waiting state before it alone
status: done
parent: E-0041
owner: alex
created: 2026-12-17T21:57:01Z
updated: 2026-12-18T19:30:12Z
transitions:
  - to: ready
    at: 2026-12-18T00:27:29Z
    by: alex
  - to: in-progress
    at: 2026-12-18T18:00:56Z
    by: agent-S-1011
  - to: review
    at: 2026-12-18T19:27:29Z
    by: agent-S-1011
  - to: done
    at: 2026-12-18T19:30:12Z
    by: orchestrator
tags: [cli]
topics: [workflow, acceptance, orchestration]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/resolvejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/orchestrate_reasons.go, flai/cmd/accept_resolve.go, flai/cmd/image.go, flai/internal/workflow/review.go, flai/internal/workflow/testdata/validating-board.md, flai/internal/serve/autoresolve_test.go, flai/internal/serve/resolvejob_test.go, design/system/workflow.md, flai/internal/workflow/review_test.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/orchestrate_reasons_test.go, flai/cmd/accept_resolve_test.go, flai/cmd/image_test.go, flai/internal/roles/conditions.go, design/issues/I-0503-on-adr-0394-s-lane-outline-a-story-with-an-epic-cannot-move-into-validating-the.md, design/issues/summary.md]
after: [S-1008]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5205
  priced_by: harness
  turns:
    - day: 2026-12-18
      ceremony: 4
      work: 64
  subagents:
    - type: general-purpose
      runs: 4
      calls: 131
      cost: 6.607
      last: 2026-12-18T18:23:57Z
  models:
    - model: claude-opus-5-5
      input: 2470
      output: 138553
      cache_read: 28916774
      cache_write: 1592437
      cost: 17.7146
  strategic:
    - kind: planner
      seconds: 205
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 50
          output: 22892
          cache_read: 4725309
          cache_write: 238692
          cost: 3.3126
    - kind: orchestrator
      seconds: 205
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 35
          output: 273
          cache_read: 1244416
          cache_write: 146878
          cost: 0.5104
        - model: claude-sonnet-5-5
          input: 4
          output: 928
          cache_read: 65253
          cache_write: 3669
          cost: 0.0589
forecast:
  duration: 1h15m
  delivery: 2026-12-18T19:41:00Z
  basis: "Its own forecast of 1h15m; 2nd in the pull order with an in-progress limit of 2, behind S-1009."
  by: flai
  at: 2026-12-18T18:00:51Z
finalized:
  by: alex
  at: 2026-12-18T00:27:27Z
---
# S-1011 flai reads the state the acceptance leaves from by its role, not the name review, and leaves stories in a waiting state before it alone

## Goal

A project whose workflow file puts a waiting state between review and the acceptance runs as the baseline does, with each pass reading the states by their role. The rebase and resolve, its auto-trigger, the close-out's reasons, the orchestrator's reasons, and the image's story lookup read "the state the transition with the `accept` effect leaves from" (S-0743, `flai/internal/workflow/review.go`), not `workitem.Review`. Stories in a waiting state before it are not rebased, resolved, or re-verified while they wait.

## Acceptance criteria

- [x] No code outside `flai/internal/workitem` and tests compares a story's status with `workitem.Review` to decide what to rebase, resolve, verify, send back, or wake the orchestrator for. Each such place reads the workflow's role through `review.go`: `autoresolve.go`, `resolvejob.go`, `verifyjob.go`, `orchestrate_reasons.go`, `flai/cmd/accept_resolve.go`, and `flai/cmd/image.go`.
- [x] With a fixture workflow file whose acceptance leaves only from a `validating` state after `review`, a test shows that a story in `review` behind main gets no rebase and resolve, that one in `validating` does, and that `flai accept --resolve` and the MCP `resolve` refuse a story in `review` with a reason that names the state it needs.
- [x] On the baseline, and on this repository's workflow file, every existing test passes unchanged.
- [x] `design/system/workflow.md` says which passes read the state by its role, as S-0743's paragraph does.

## Tasks
- T-4281 Add a fixture board whose acceptance leaves only from validating after review, and the role helpers the passes read
- T-4282 flai serve's rebase and resolve, its auto-trigger, and its stop read the state the acceptance leaves from
- T-4283 flai accept --resolve and the agent image lookup read the workflow's roles, not the name review
- T-4284 The orchestrator's built-in triggers read the state a story waits in by its role, as S-1008's ADR decides
- T-4285 workflow.md says which passes read the acceptance's state by its role, and no comparison with workitem.Review is left

## Notes

- Found on 2026-12-17: `grep -rn 'workitem\.Review\b'` outside tests lists `resolvejob.go` (4), `autoresolve.go`, `verifyjob.go`, `orchestrate_reasons.go`, `accept_resolve.go`, and `image.go` (1 each). The task's first step is to list them again.
- `after`: S-1008, whose ADR says that stories waiting before the lane are never rebased.

### Planning

Written by planner-S-1011 on 2026-12-18. The plan, its layers, and its assumptions are summarised on the plan's thread on S-1011.

The grep was run again on 2026-12-18 and lists the same nine comparisons: `resolvejob.go` lines 53, 270, 294, and 344; `autoresolve.go` 99; `verifyjob.go` 330; `orchestrate_reasons.go` 60 (the built-in trigger `moved` to `review`); `accept_resolve.go` 83; `image.go` 491. `review.go` already gives `AcceptFrom` and `AwaitsAcceptance`, which the forge pass and the merge queue read (S-0743).

Touches:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/serve/autoresolve.go` | declared | The auto-trigger's list of stories in review (criterion 1). |
| `flai/internal/serve/resolvejob.go` | declared | `resolveRefusal`, `stay`, `stopped`, and `sendBack` (criterion 1). |
| `flai/internal/serve/verifyjob.go` | declared | The stop of a resolve job whose story left review (criterion 1). |
| `flai/internal/serve/orchestrate_reasons.go` | declared | The built-in trigger on a move to `review` (criterion 1). |
| `flai/cmd/accept_resolve.go` | declared | The refusal of `flai accept --resolve`, which the MCP `resolve` reaches through its accepter (criteria 1, 2). |
| `flai/cmd/image.go` | declared | `projectAgents`' lookup of the stories that need an agent image (criterion 1). |
| `flai/internal/workflow/review.go` | declared | Any helper the passes need beside `AwaitsAcceptance`, such as the states a story's agent may run in for `image.go`. |
| `flai/internal/workflow/testdata/validating-board.md` | declared | Narrowed from the declared folder `flai/internal/workflow/testdata` to the one fixture criterion 2 needs, which the first task writes. The folder holds only `e2e-board.md` today, which this story does not change. |
| `flai/internal/serve/autoresolve_test.go` | declared | Criterion 2's no-resolve-in-review and resolve-in-validating case. |
| `flai/internal/serve/resolvejob_test.go` | declared | Criterion 2's refusal from the serve side. |
| `design/system/workflow.md` | declared | Criterion 4, the paragraph beside S-0743's in § What waits on an acceptance (S-0296). |
| `flai/internal/workflow/review_test.go` | layout | The fixture's roles read back: `AcceptFrom` is `validating` alone. |
| `flai/internal/serve/verifyjob_test.go` | co-change, layout | `flai touches suggest` lists it at 6%; the stop on leaving the acceptance state is tested there. |
| `flai/internal/serve/orchestrate_reasons_test.go` | layout | The built-in trigger read by role. |
| `flai/cmd/accept_resolve_test.go` | layout | Criterion 2's refusal naming the state it needs. |
| `flai/cmd/image_test.go` | layout | The image lookup on the fixture board. |

Left out: `flai touches suggest` leads with `design/system/flai-cli.md` (56%) and `docs/users/flai.md` (56%). On the baseline and on this repository's board the accept state is `review`, so no command's behaviour or words change there, and criterion 4 names `workflow.md` as the one document to change. `flai/internal/mcpserver/resolve.go` is left out too: the MCP `resolve` runs `flai accept --resolve` on the host through its accepter, so the refusal in `accept_resolve.go` is its refusal.

`after`: S-1008. This story reads S-1008's ADR: that stories waiting before the lane are never rebased, and whether the orchestrator wakes on a story's move into the state it approves stories in (`review`) or into the lane. The orchestrator task follows that decision.

Topics: `orchestration` was added, since one task changes the orchestrator's built-in triggers.

Figures:

- Forecast: 1h15m, raised from `flai forecast`'s 30m (median 118 s per unit of size times 15). The nine comparisons sit in six files of two packages, and several have no workflow at hand: `builtinTriggers` is a static list naming `review`, and `image.go`'s lookup needs a role that is not "awaits acceptance". Criterion 2 needs a new fixture board and tests in `serve` and `cmd`. Delivery is `flai forecast`'s 2026-12-18T22:24Z plus the 45m added.
- Cost of delay: no value yet. Neither S-1011 nor E-0041 has inputs, so `flai cod` cannot work one out. TH-1540 already asks the operator for an input on E-0041 and recommends `time_lost_per_cycle: 4h`; it is not asked again here. Once the input is set, the value is written on the next plan.

### Accepted by the orchestrator

- Verified: 749e920d4417534207803fd609e202f4b3de51c2
- At: 2026-12-18T19:30:12Z

Verdict: pass
- 1: flai/internal/workflow/review.go, flai/internal/serve/autoresolve.go, flai/internal/serve/resolvejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/orchestrate_reasons.go, flai/cmd/accept_resolve.go, flai/cmd/image.go, flai/internal/roles/conditions.go
- 2: flai/internal/workflow/testdata/validating-board.md, flai/internal/serve/autoresolve_test.go, flai/internal/serve/resolvejob_test.go, flai/cmd/accept_resolve_test.go, flai/internal/workflow/review_test.go, flai/internal/serve/verifyjob_test.go
- 3: flai/internal/serve/orchestrate_reasons_test.go, flai/cmd/image_test.go, flai/internal/workflow/review_test.go
- 4: design/system/workflow.md
