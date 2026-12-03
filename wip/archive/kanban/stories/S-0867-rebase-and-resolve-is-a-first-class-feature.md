---
id: S-0867
type: story
nature: improvement
title: Rebase and resolve is a first-class feature
status: done
owner: alex
created: 2026-12-03T20:46:56Z
updated: 2026-12-03T21:48:29Z
transitions:
  - to: ready
    at: 2026-12-03T20:46:58Z
    by: alex
  - to: in-progress
    at: 2026-12-03T20:47:04Z
    by: agent-S-0867
  - to: review
    at: 2026-12-03T21:47:06Z
    by: agent-S-0867
  - to: done
    at: 2026-12-03T21:48:29Z
    by: orchestrator
tags: [dashboard, cli]
topics: [verify, acceptance, serve]
touches: [flaiover/src, design/adrs, design/adrs/README.md, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/resolvejob.go, flai/internal/verify/story.go, flai/internal/verify/behindmain.go, flai/internal/verify/asacceptance_reuse_test.go, flai/cmd/verify.go, scripts/close-out.sh, template/root/scripts/close-out.sh, flai/internal/serve/verifyjob_container.go, flai/internal/workitem/boardview.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/board_rebase.go, flai/internal/hostapi/board_rebase_test.go, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, flaiover/src/lib/server/board.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/board.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, template/CHANGELOG.md, flai/internal/serve/resolvejob_test.go, flai/internal/serve/serve.go, docs/users/flai-reference.md, flai/cmd/verify_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3614
  priced_by: harness
  turns:
    - day: 2026-12-03
      ceremony: 8
      work: 66
  models:
    - model: claude-haiku-5-5
      input: 78
      output: 27511
      cache_read: 3025221
      cache_write: 242904
      cost: 0.2108
    - model: claude-opus-5-5
      input: 560
      output: 183536
      cache_read: 37803282
      cache_write: 1479661
      cost: 19.6713
  strategic:
    - kind: planner
      seconds: 412
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 94
          output: 49596
          cache_read: 6944808
          cache_write: 248170
          cost: 0.5406
        - model: claude-opus-5-5
          input: 64
          output: 19047
          cache_read: 5320971
          cache_write: 219235
          cost: 3.1993
    - kind: orchestrator
      seconds: 141
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 43
          output: 371
          cache_read: 1447386
          cache_write: 221466
          cost: 0.5451
        - model: claude-sonnet-5-5
          input: 6
          output: 50
          cache_read: 49174
          cache_write: 40060
          cost: 0.0739
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-03T20:46:56Z
  value: 150
  by: planner-S-0867
  at: 2026-12-03T20:55:39Z
forecast:
  duration: 2h
  delivery: 2026-12-03T22:48:00Z
  basis: "Adjusted from flai forecast's 15m, which sized the story by 2 folder touches: five tasks over flai serve, flai verify, the host API, and flaiover, against 65m (S-0824) and 72m (S-0845) for one-part changes to the same job; delivery counts from the start at 20:48Z."
  by: planner-S-0867
  at: 2026-12-03T20:55:39Z
---
# S-0867 Rebase and resolve is a first-class feature

## Goal

If a story in review needs to be rebased, tested, then resolved due to changes landing on main, it needs to be a first-class, fully automated behavior. It should not rely on the user clicking a button.

When work needs to be rebased, it should take place automatically. Rebase should begin without an agent and then only escalate to an agent if there are conflicts or changes required.

## Acceptance criteria
- [x] When a story needs to be rebased, it happens automatically - never prompt the user
- [x] An agent should only be invoked where programmatic automation for things like simple rebase calls cannot be implemented
- [x] If no code was changed, *do not* re-run all the automated test suites as part of the rebase work
- [x] If a conflict occurs, have an agent resolve the conflict
- [x] Display a status message on the story card to say what step of the rebase it's on. e.g. rebasing: resolving conflicts

## Tasks
- T-3697 flai serve asks for rebase and resolve on its own for a review story behind main
- T-3698 A rebase and resolve job's close-out reuses every tier when the story's patch is unchanged and main's new paths overlap nothing it changes
- T-3699 board.get gives each story card the rebase step it is on
- T-3700 The board card shows the rebase step and the board reloads as the job moves
- T-3701 Record automatic rebase and resolve in an ADR, the living design, the docs, and the changelogs

## Notes

### Planning

Touches, by source:

- Declared: `flaiover/src`, kept as a folder touch because the operator declared it; in the claim the files T-3700 names narrow it (ADR-0096). The declared `flaiover/cmd` does not exist and the story's agent removed it.
- Tasks (layout, from the story's agent's tasks and the explorer's read of the code): the files T-3697 to T-3701 name, in `flai/internal/serve`, `flai/internal/verify`, `flai/cmd/verify.go`, `scripts/close-out.sh` and its template copy, `flai/internal/workitem/boardview.go`, `flai/internal/hostapi`, and `flaiover/src`.
- Design: `design/adrs`, kept as a folder touch because T-3701 writes a new ADR whose file name no task can know until `flai adr new` numbers it, and `design/adrs/README.md`, the index it regenerates. `design/system/flai-cli.md` (§ The close-out job), `design/system/flaiover-dashboard.md` (§ Views, the `/board` row), `docs/users/flai.md` (§ Accept and release, § The close-out job), `docs/users/flaiover.md` (§ Board), and `template/CHANGELOG.md` (the close-out script changes in the template).
- Co-change: `flai touches suggest` ranked `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `design/system/flai-cli.md`, and `docs/users/flai.md` first among files outside the code; all four are taken. Its `flai/internal/hostapi/writes.go` and `flai/cmd/serve_actions.go` are left out: no host method or host action is added.

Figures:

- Forecast 2h, adjusted from `flai forecast`'s 15m, which sized the story by its two folder touches. The story is five tasks over flai serve, flai verify, the host API, and flaiover; S-0824 (one change to the resolve job's close-out and its review page) took 65 minutes of agent time and S-0845 (the orchestrator's `resolve`) 72. Delivery is 2h after the start at 20:48Z.
- Cost of delay 150 USD a week, as `flai cod` gives it from the operator's input of 1h lost per cycle; it stands, since nothing in the story argues for another figure.

No `after`: the story reads nothing an open story writes; it builds on ADR-0313, ADR-0330, and ADR-0331, all accepted.

### Accepted by the orchestrator

- Verified: 9fa40d176fd1b4de83d0e06fdaab39ac6676183c
- At: 2026-12-03T21:48:29Z

Verdict: pass — flai verify S-0867 --last passed every step at 9fa40d176fd1b4de83d0e06fdaab39ac6676183c; the diff meets all five criteria.
- 1: flai/internal/serve/autoresolve.go, flai/internal/serve/verifyjob.go, flai/internal/serve/serve.go, flai/internal/serve/resolvejob.go, flai/internal/serve/autoresolve_test.go
- 2: flai/internal/serve/autoresolve.go, flai/internal/serve/verifyjob.go, flai/internal/serve/resolvejob.go
- 3: flai/internal/verify/story.go, flai/internal/verify/behindmain.go, scripts/close-out.sh, template/root/scripts/close-out.sh, flai/cmd/verify.go, flai/internal/verify/asacceptance_reuse_test.go
- 4: flai/internal/hostapi/board_rebase.go, flai/internal/serve/resolvejob.go
- 5: flai/internal/workitem/boardview.go, flai/internal/hostapi/board_rebase.go, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/server/board.ts, flaiover/src/routes/board/+page.svelte
