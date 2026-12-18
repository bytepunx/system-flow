---
id: S-1010
type: story
nature: remediation
title: flai serve asks for a story's rebase and resolve only when main brought in paths the acceptance's verify_behind_main would count
status: done
parent: E-0041
owner: alex
created: 2026-12-17T21:56:51Z
updated: 2026-12-18T01:36:07Z
transitions:
  - to: ready
    at: 2026-12-18T00:27:23Z
    by: alex
  - to: in-progress
    at: 2026-12-18T00:27:29Z
    by: agent-S-1010
  - to: review
    at: 2026-12-18T01:34:05Z
    by: agent-S-1010
  - to: done
    at: 2026-12-18T01:36:07Z
    by: orchestrator
tags: [cli]
topics: [acceptance, merge-queue]
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go, design/system/flai-cli.md, docs/users/flai.md, design/adrs, design/adrs/README.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4006
  priced_by: harness
  turns:
    - day: 2026-12-18
      ceremony: 2
      work: 47
  subagents:
    - type: general-purpose
      runs: 2
      calls: 43
      cost: 1.8602
      last: 2026-12-18T01:03:42Z
  models:
    - model: claude-opus-5-5
      input: 202
      output: 62367
      cache_read: 16961448
      cache_write: 803197
      cost: 9.6605
  strategic:
    - kind: planner
      seconds: 326
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 22
          output: 15676
          cache_read: 499458
          cache_write: 85859
          cost: 0.0236
        - model: claude-opus-5-5
          input: 54
          output: 22404
          cache_read: 5319706
          cache_write: 236473
          cost: 3.404
    - kind: orchestrator
      seconds: 149
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 53
          output: 368
          cache_read: 1997958
          cache_write: 226236
          cost: 0.8142
        - model: claude-sonnet-5-5
          input: 2
          output: 806
          cache_read: 41005
          cache_write: 1023
          cost: 0.0361
forecast:
  duration: 1h
  delivery: 2026-12-18T16:35:00Z
  basis: "flai forecast gave 34m: 167 s per unit of size times 12 (4 criteria, 8 touches) over 87 done remediation stories on claude-opus-5-5; raised to 1h for three tasks in sequence across two packages and a close-out of a flai/ change, about 13 minutes on its own"
  by: planner-S-1010
  at: 2026-12-18T00:08:34Z
finalized:
  by: alex
  at: 2026-12-18T00:27:21Z
---
# S-1010 flai serve asks for a story's rebase and resolve only when main brought in paths the acceptance's verify_behind_main would count

## Goal

A story in review is rebased and re-verified only when the main branch it would land on changed something its acceptance would check again. Today `lookBehind` in `flai/internal/serve/autoresolve.go` (S-0867) asks for a rebase and resolve whenever main gains any commit outside `wip/`. So a digest entry, an issue file, or a change to an unrelated package costs a story a full close-out, about 13 minutes for one that changes `flai/`.

## Acceptance criteria

- [x] `lookBehind` asks for a rebase and resolve only when the acceptance's preview for the story at main's head would list `verify_behind_main`, or main brought in a commit that changes a path the story's branch changes, so that its rebase could stop. It reads the same paths, the same leave-outs (`wip/`, and `design/digest/`, `design/analysis/`, and `design/issues/` where the branch does not change them, ADR-0342 §4), and the same overlap rule (ADR-0303) as the gate, through one shared function rather than a copy.
- [x] A test: a story in review whose main gains only a digest entry, only an issue file, or only a change to a Go package the story neither changes nor imports, is not asked for. One whose main changes a path in its change set is asked for once, as today.
- [x] The journal's `asked` line names the overlapping paths that made the request, in place of every path outside `wip/`.
- [x] An ADR records the narrowed trigger, amending S-0867's, and `design/system/flai-cli.md` says what triggers the request.

## Tasks
- T-4278 verify exports one function that gives a story's main paths since its last passing verify, the leave-outs, and the paths that overlap its change set
- T-4279 lookBehind asks for a rebase and resolve only when the gate would send back a tier or main changed a path the branch changes, and the asked line names those paths
- T-4280 An ADR amending ADR-0338 records the narrowed trigger, and flai-cli.md and the users guide say what triggers the request

## Notes

- On 2026-12-11, from 06:19 to 08:56, S-0940 was asked for six times. Each `asked` line began with digest entries (`design/digest/D-0554-...`, `D-0659-...`, `D-0687-...`), although `verify_behind_main` leaves `design/digest/` out. See E-0041's Notes.
- With the merge queue off, an acceptance still waits on `verify_behind_main`, so the gate stays as it is; this story only stops flai serve from asking for work the gate would not need.
- Independent of the rest of E-0041; it can be pulled first. Once S-1009 is accepted, its `revalidations` show the effect.

### Planning

Touches, and where each came from:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/serve/autoresolve.go` | declared | `lookBehind`, `behindMain`, and `askBehind` decide the request and write the journal's `asked` line |
| `flai/internal/serve/autoresolve_test.go` | declared | criterion 2's test; its `behindGit` fake needs cases for any new git call |
| `design/system/flai-cli.md` | declared | § Commands › The close-out job, the bullet "Rebase and resolve on its own (S-0867)", item **The request.** |
| `design/adrs` | declared | the new ADR's file, whose number and slug `flai adr new` gives when it runs |
| `design/adrs/README.md` | layout | the ADR index flai writes again with the new ADR |
| `flai/internal/verify/behindmain.go` | layout | the gate's code: `BehindMainWhen`, `behindMainOf`, `mainPathsSinceVerify`, and `overlappingMainPaths`, which the shared function comes from |
| `flai/internal/verify/behindmain_test.go` | layout | tests of the shared function |
| `docs/users/flai.md` | design | § Accept and release says what flai serve asks for on its own: "lacks commits of main outside `wip/`" |

`flai touches suggest S-1010` listed only co-changed documents: `docs/users/flai.md` at 48%, then `docs/operators/index.md`, `design/system/workflow.md`, and others. Only `docs/users/flai.md` describes the trigger, so it is the only one kept. `docs/users/flaiover.md` says only that a story behind main is rebased, which stays true. `flai/internal/verify/overlap.go` (`OverlappingPaths`) stays as it is, since the gate already wraps it. `flai/internal/serve` already imports `verify`, so the shared function adds no import cycle.

The folder touch `design/adrs` is kept because the ADR's file name is unknown until `flai adr new` writes it. The tasks name `design/adrs/README.md` instead, and `flai task done` widens the story's touches with the ADR's file once it is committed.

S-1011 and S-1012 of E-0041 also change `design/system/flai-cli.md`. This story writes only the **The request.** item under "Rebase and resolve on its own (S-0867)" in § The close-out job, and only the paragraph of `docs/users/flai.md` § Accept and release that says what `flai serve` asks for on its own.

No `after`: the story reads no output of another open story.

Tasks, in three layers, one task each:

1. T-4278: the shared function in `flai/internal/verify/behindmain.go`.
2. T-4279: `lookBehind` calls it. It waits for T-4278, whose function it calls.
3. T-4280: the ADR, `flai-cli.md`, and `docs/users/flai.md`. It waits for T-4279, since it describes the trigger as built.

Forecast: `flai forecast S-1010` gave 34m: 167 s per unit of size, times size 12 (4 criteria, 8 touches), over 87 done remediation stories on claude-opus-5-5. It is raised to 1h. The three tasks run one after another across two packages. The story's close-out runs `integration` and `smoke` for a change under `flai/`, about 13 minutes on its own (E-0041's Notes). The delivery moves by the same 26 minutes, from 16:09Z to 16:35Z on 2026-12-18.

Cost of delay: no value yet. `flai cod S-1010` refuses, because neither S-1010 nor E-0041 has inputs. TH-1540 asks the operator for E-0041's input, recommending `time_lost_per_cycle: 4h`. That one input on the epic values S-1010 by its forecast share, so no separate input is asked for on S-1010. The plan's thread waits on it.

### Accepted by the orchestrator

- Verified: f300acc66ff21dfdf9390b879935c54b5ca7cb33
- At: 2026-12-18T01:36:07Z

Verdict: pass at f300acc66ff21dfdf9390b879935c54b5ca7cb33
- 1: flai/internal/serve/autoresolve.go, flai/internal/verify/behindmain.go
- 2: flai/internal/serve/autoresolve_test.go, flai/internal/verify/behindmain_test.go
- 3: flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go
- 4: design/adrs/0395-flai-serve-asks-on-its-own-for-a-story-s-rebase-and-resolve-only-when-main.md, design/adrs/README.md, design/system/flai-cli.md, docs/users/flai.md
