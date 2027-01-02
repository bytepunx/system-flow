---
id: S-1147
type: story
nature: remediation
title: The close-out commits edits made while its tiers ran and records its pass at that commit
status: ready
owner: alex
created: 2027-01-02T08:59:05Z
updated: 2027-01-02T11:01:45Z
transitions:
  - to: ready
    at: 2027-01-02T10:25:31Z
    by: orchestrator
tags: [cli]
topics: [workflow, testing]
touches: [design/adrs/README.md, design/system/workflow.md, design/system/workflow-agents.md, design/system/flai-cli.md, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/reuse.go, flai/internal/verify/record.go, flai/internal/verify/record_test.go, flai/internal/verifyrecord/record.go, flai/cmd/verify.go, flai/cmd/verify_test.go, docs/users/flai-reference.md, scripts/close-out.sh, template/root/scripts/close-out.sh, flai/internal/closeout/script_test.go, scripts/README.md, template/root/scripts/README.md, template/CHANGELOG.md, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_container.go, flai/internal/serve/verifyjob_test.go, docs/users/flai.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/issues/I-0519-the-close-out-commits-edits-made-while-its-tiers-ran-and-records-its-pass-at.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 271
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 38
          output: 28279
          cache_read: 4679026
          cache_write: 317117
          cost: 4.0385
    - kind: orchestrator
      seconds: 199
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 28
          output: 243
          cache_read: 1367929
          cache_write: 147007
          cost: 1.9282
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:05Z
  value: 25
  by: planner-S-1147
  at: 2027-01-02T10:23:41Z
forecast:
  duration: 1h18m
  delivery: 2027-01-02T14:59:00Z
  basis: "Its own forecast of 1h18m; 7th in the pull order with an in-progress limit of 2, behind S-1115, S-1240, S-1152, S-0997, S-1148, S-1118, S-1153 and S-1149."
  by: flai
  at: 2027-01-02T11:01:45Z
finalized:
  by: orchestrator
  at: 2027-01-02T10:24:46Z
---
# S-1147 The close-out commits edits made while its tiers ran and records its pass at that commit

## Goal

This story remediates [I-0519](../../../design/issues/I-0519-the-close-out-commits-edits-made-while-its-tiers-ran-and-records-its-pass-at.md), "The close-out commits edits made while its tiers ran and records its pass at that commit". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0519 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0519 is closed with `flai issue close I-0519 --reason` saying what fixed it

## Tasks
- T-4969 An ADR says a close-out commits before its tiers run and that a worktree changed during the run gets no pass
- T-4970 flai verify gives no pass, and leaves no tier to reuse, when its worktree changed while it ran
- T-4971 Both close-out scripts commit before flai verify and stop on an edit made while the tiers ran
- T-4972 flai serve's close-out of a container story commits first, and a verdict is kept under a later commit only when that commit adds issue files alone
- T-4973 The user guide and the conventions say what a close-out commits and when, and I-0519 is closed

## Notes

Cost of delay inputs set by flai from I-0519. time_lost_per_cycle 10m: 15m per occurrence × 1 occurrence ÷ 1.5 cycles of 168h (first reported 2026-12-22T17:16:13Z, 10.7 days before this story).

### Planning

**Cause, read in the code.** `scripts/close-out.sh` runs `git add -A` after its tiers, so its commit takes whatever was edited meanwhile. `verifyPass.keep` in `flai/internal/serve/verifyjob.go` then keeps the pass under that commit without comparing it with what was verified. `flai verify` reads whether the worktree is clean once, as it begins, so it does not see the edit either.

**Solution.** The close-out commits before its tiers run, and a run whose worktree changed meanwhile records no pass. The issue offers the two as alternatives. The plan takes both: committing first puts the tiers on a commit, and the check in `flai verify` and `flai serve` covers projects with an older script or none.

**Touches.** The story declared none.

- Design, from the decisions the cause rests on (ADR-0229 §5, ADR-0156, ADR-0415): `design/adrs/README.md`, `design/system/workflow.md`, `design/system/workflow-agents.md`, `design/system/flai-cli.md`. The ADR's own file has no name yet.
- Layout, the code that runs, records, and commits: the files under `flai/internal/verify`, `flai/internal/verifyrecord`, `flai/internal/serve`, `flai/internal/closeout`, and `flai/cmd`, and both close-out scripts.
- Co-change, from `flai touches suggest` on those files: `docs/users/flai.md`, `docs/users/flai-reference.md`, both `scripts/README.md`, `template/CHANGELOG.md`, and both copies of `work-management.md`. Both copies of `delegation.md` were added because they state the behavior this story removes.
- Goal: the issue's file and `design/issues/summary.md`.
- Left out of what co-change lists: `docs/operators/index.md`, `docs/operators/settings.md`, and `design/system/project-manifest.md`, since no setting, command, or host action changes.

**Forecast.** flai's 1h18m stands. S-1095, S-1097, S-1104, and S-1107, remediations of the same shape (an ADR, Go code, and its documents), took 40 to 53 minutes of agent time. This one changes two scripts and the container's close-out as well.

**Cost of delay.** flai's 25 USD a week stands: 10 minutes lost per weekly cycle at 150 USD an hour. It rests on one occurrence.

**After.** None. S-1123 and S-1127 change some of the same files, and neither writes anything this story reads.
