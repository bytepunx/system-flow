---
id: S-0981
type: story
nature: improvement
title: The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there
status: done
owner: alex
created: 2026-12-17T08:26:22Z
updated: 2026-12-17T11:28:54Z
transitions:
  - to: ready
    at: 2026-12-17T08:33:40Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T10:10:12Z
    by: agent-S-0981
  - to: review
    at: 2026-12-17T11:27:02Z
    by: agent-S-0981
  - to: done
    at: 2026-12-17T11:28:54Z
    by: orchestrator
tags: [cli]
topics: [assistant]
touches: [flai/internal/guard/update.go, flai/internal/guard/update_test.go, flai/internal/guard/push.go, flai/internal/guard/commit.go, flai/internal/guard/guard.go, flai/internal/roles/conditions.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, flai/internal/manifest/settings.go, flai/cmd/guard.go, docs/users/flai-reference.md, docs/users/flai.md, docs/operators/settings.md, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/adrs/README.md, template/CHANGELOG.md, design/issues/I-0499-the-assistant-cannot-fetch-pull-or-check-out-a-branch-in-another-repository-so.md, design/issues/summary.md, design/adrs/0388-the-operator-s-assistant-brings-another-repository-s-clone-up-to-date-with-git.md, flai/internal/guard/commit_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 4622
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 2
      work: 37
  subagents:
    - type: general-purpose
      runs: 3
      calls: 79
      cost: 5.202
      last: 2026-12-17T10:28:45Z
  models:
    - model: claude-opus-5-5
      input: 256
      output: 113763
      cache_read: 17781141
      cache_write: 1176716
      cost: 12.7187
  strategic:
    - kind: planner
      seconds: 247
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 292
          output: 1167
          cache_read: 12876443
          cache_write: 847193
          cost: 0.9363
        - model: claude-opus-5-5
          input: 612
          output: 29046
          cache_read: 42113613
          cache_write: 2501049
          cost: 14.1625
    - kind: orchestrator
      seconds: 176
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 31
          output: 284
          cache_read: 1412613
          cache_write: 146839
          cost: 0.5615
        - model: claude-sonnet-5-5
          input: 6
          output: 73
          cache_read: 45104
          cache_write: 36283
          cost: 0.0683
cost_of_delay:
  inputs:
    penalty_per_week: 100
    by: orchestrator
    at: 2026-12-17T08:28:26Z
  value: 100
  by: planner-S-0981
  at: 2026-12-17T08:30:25Z
forecast:
  duration: 1h30m
  delivery: 2026-12-17T11:56:00Z
  basis: "Its own forecast of 1h30m; 1st in the pull order with an in-progress limit of 2, behind S-0980 and S-0991."
  by: flai
  at: 2026-12-17T09:44:00Z
finalized:
  by: alex
  at: 2026-12-17T08:26:47Z
---
# S-0981 The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there

## Goal

This story remediates [I-0499](../../../design/issues/I-0499-the-assistant-cannot-fetch-pull-or-check-out-a-branch-in-another-repository-so.md), "The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0499 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0499 is closed with `flai issue close I-0499 --reason` saying what fixed it

## Tasks
- T-4150 Decide in an ADR which git commands bring another repository's clone up to date for the assistant, under which permission, and which forms stay refused
- T-4151 Grant the assistant git fetch, ls-remote, switch, checkout, and fast-forward merge and pull outside the project in its role files
- T-4152 Hold the assistant's git fetch, ls-remote, switch, checkout, and fast-forward merge and pull to the ADR's setting in flai guard, refusing every form that discards or rewrites
- T-4153 Document how the assistant brings another repository's clone up to date in the settings text, the design, the operators' and users' docs, and the changelog
- T-4154 Close I-0499 with flai issue close, saying which commands the assistant may now run to bring a clone up to date

## Notes

### Planning

Planned by planner-S-0981. The plan's thread is on S-0981.

Proposed fix, for T-4150's ADR to settle. Let the assistant run these in a repository outside this project, each as `git -C <full path>`:

- `fetch` and `ls-remote`
- `switch` and `checkout` of a branch or tag
- `merge --ff-only` and `pull --ff-only`

They open under `commit_repos`, as S-0976's `git add`, `commit`, and `tag` do (ADR-0386). Forms that discard local changes, reset a branch, merge other than fast-forward, prune or force refs, or run a program stay refused, and so does each command in this project.

Touches. The story declared none, and `flai touches suggest` needs seed paths. It was seeded with `flai/internal/guard/commit.go`, `flai/internal/guard/push.go`, and `flai/internal/roles/conditions.go`, the files S-0976 read its commands in.

- Co-change, from those seeds: `flai/internal/roles/roles.go`, `roles_test.go`, `conditions_test.go`, `baseline_test.go`, `baseline/assistant.md`, `flai/internal/guard/guard.go`, `guard_refusals.go`, `roles.go`, `assist_test.go`, `design/workflows/roles/assistant.md`, `template/root/design/workflows/roles/assistant.md`, `docs/users/flai-reference.md`, `flai/cmd/guard.go`, `flai/cmd/guard_test.go`, `docs/operators/settings.md`.
- Layout, from S-0976's touches for the same kind of change: `flai/internal/guard/guard_tables.go`, `flai/internal/manifest/settings.go`, `design/workflows/roles/README.md`, `template/root/design/workflows/roles/README.md`, `template/CHANGELOG.md`, `docs/users/flai.md`, `design/system/project-manifest.md`, `design/system/flai-cli.md`.
- Design: `design/system/strategic-agents.md`, whose section "What it does for the operator (S-0970)" lists what each assistant permission opens. Also `design/adrs/README.md`, the index of the new ADR. The ADR's own file is named by `flai adr new`, and `flai task done` adds it to the touches.
- New, by layout: `flai/internal/guard/update.go` and `update_test.go`, beside `commit.go` and `push.go`, for T-4152 to read the new commands in.
- Criterion 2: I-0499's file and `design/issues/summary.md`, which `flai issue close` writes.

The story keeps no folder touch. It names no `after`, since it reads no output of an open story. S-0980 also changes `flai guard` for the assistant, but it writes nothing this story builds on, so a trial merge judges the overlap.

Forecast 1h30m, delivery 2026-12-17T10:32:00Z.

- `flai forecast` gave 1h6m: 115 s per unit of size over 232 done improvement stories on claude-opus-5-5, times size 34 (2 criteria, 32 touches). The story is third in the pull order.
- Raised because S-0974 spent 1h03m in progress on one command family the guard reads, and S-0976 1h52m on two. This story adds four git commands with their refused forms, an ADR, and an issue close.
- Delivery is flai's 10:08, moved by the 24 minutes added.

Cost of delay 100 USD a week, as `flai cod` works it out from `penalty_per_week: 100`. The orchestrator set that input on TH-1502, as the planner recommended there. It matches S-0976, whose work this story finishes. The figure stands.

### Accepted by the orchestrator

- Verified: d5de2b1d66e6440e1c7955ef3586e72a006db66b
- At: 2026-12-17T11:28:54Z

Verdict: pass. Both criteria met at d5de2b1; the close-out passed every step there; every changed file is under the story's touches.
- 1: flai/internal/guard/update.go, flai/internal/guard/update_test.go, flai/internal/guard/guard.go, flai/internal/guard/commit.go, flai/internal/guard/commit_test.go, flai/internal/guard/push.go, flai/cmd/guard.go, flai/internal/roles/conditions.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, design/adrs/0388-the-operator-s-assistant-brings-another-repository-s-clone-up-to-date-with-git.md
- 2: design/issues/I-0499-the-assistant-cannot-fetch-pull-or-check-out-a-branch-in-another-repository-so.md, design/issues/summary.md
