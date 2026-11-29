---
id: S-0863
type: story
nature: improvement
title: A project that lists no shared paths gets overlap conversations on design/issues/summary.md, which flai generates, and on additive issue bumps, each waking another story's agent
status: done
owner: alex
created: 2026-11-29T08:09:18Z
updated: 2026-11-29T10:04:12Z
transitions:
  - to: ready
    at: 2026-11-29T08:53:10Z
    by: orchestrator
  - to: in-progress
    at: 2026-11-29T08:53:31Z
    by: agent-S-0863
  - to: review
    at: 2026-11-29T10:02:59Z
    by: agent-S-0863
  - to: done
    at: 2026-11-29T10:04:12Z
    by: orchestrator
tags: [flai]
topics: [cli, git, manifest, workflow]
touches: [flai/internal/manifest/shared.go, flai/internal/manifest/shared_test.go, flai/internal/workitem/hold.go, flai/internal/workitem/hold_test.go, flai/internal/itemedit/claim_test.go, flai/internal/check/items_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, design/adrs, design/system/workflow.md, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai.md, design/issues/I-0432-a-project-that-lists-no-shared-paths-gets-overlap-conversations-on-design.md, design/issues/summary.md, docs/users/flai-reference.md, flai/cmd/shared.go, flai/internal/mcpserver/shared.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2156
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-11-29
      ceremony: 1
      work: 30
  models:
    - model: claude-opus-5-5
      input: 190
      output: 1181
      cache_read: 10745859
      cache_write: 743489
      cost: 4.4664
  strategic:
    - kind: orchestrator
      seconds: 204
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 52
          output: 470
          cache_read: 1997476
          cache_write: 184181
          cost: 0.7073
        - model: claude-sonnet-5-5
          input: 4
          output: 40
          cache_read: 13854
          cache_write: 30235
          cost: 0.0364
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-11-29T08:09:18Z
  value: 75
  by: planner-S-0863
  at: 2026-11-29T08:51:56Z
forecast:
  duration: 2h30m
  delivery: 2026-11-29T17:00:00Z
  basis: "flai forecast's 2m counted 2 criteria and no touches; raised to 2h30m for an ADR, four design and docs edits, and a built-in shared set with tests at four overlap sites, as comparable claim-rule remediations took, third in the pull order with three in progress"
  by: planner-S-0863
  at: 2026-11-29T08:51:56Z
finalized:
  by: orchestrator
  at: 2026-11-29T08:52:51Z
---
# S-0863 A project that lists no shared paths gets overlap conversations on design/issues/summary.md, which flai generates, and on additive issue bumps, each waking another story's agent

## Goal

This story remediates [I-0432](../../../design/issues/I-0432-a-project-that-lists-no-shared-paths-gets-overlap-conversations-on-design.md), "A project that lists no shared paths gets overlap conversations on design/issues/summary.md, which flai generates, and on additive issue bumps, each waking another story's agent". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0432 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0432 is closed with `flai issue close I-0432 --reason` saying what fixed it

## Tasks
- T-3677 Record in an ADR and the design that flai's built-in shared set, the issues folder and the ADR index, clears every overlap whatever claims.shared says
- T-3678 Add flai's built-in shared set to Repo.SharedClaims, so a project with no claims.shared gets no hold, wip.overlap, or grown-claim message on the issues folder or the ADR index
- T-3679 Leave issue files out of the task-close notice, as the generated files are, so an issue bump tells no other story
- T-3680 Close I-0432 with the reason that the built-in shared set and the task-close notice fixed it

## Notes

Cost of delay inputs set by flai from I-0432. time_lost_per_cycle 30m carried over from I-0432's Impact section. Its Impact time_lost_per_cycle was taken rather than the 6m derived from its cost and count.

### Planning

Proposed remedy, from I-0432's instances: flai keeps a built-in shared set that it adds to the manifest's `claims.shared` wherever an overlap is judged. The set is the design folder's `issues` folder and the ADR index, `<design>/adrs/README.md`. flai writes `summary.md` and the ADR index again at every rebase (ADR-0098, ADR-0228), and merges an issue file both sides changed by its instances (ADR-0126). So no overlap there can be a real conflict. The pull hold, `wip.overlap`, the grown-claim message, the ask about a held story (ADR-0134), and the acceptance notice all read the set through `Repo.SharedClaims`. The task-close notice leaves out issue files, as it already leaves out the generated files. The template already ships `design/adrs` and `design/issues` in `claims.shared` (`template/root/system-flow.yaml.tmpl`), so a project meets I-0432 only when its manifest predates that block or lost it, as authstar's did.

Out of scope: the inbox's `message` change for a settled entry. ADR-0154 §2 keeps it on purpose, and flai serve starts no agent for a settled reply. The settled conversations the instances name were opened again by flai's own overlap messages, which this story removes.

Touches, by source:

- Declared: none.
- Layout, from the code the explorer read: `flai/internal/manifest/shared.go` (`Claims`, `Covers`, `Match`) and its test, where the built-in set is defined; `flai/internal/workitem/hold.go` (`Repo.SharedClaims`), which every overlap site reads; `flai/internal/workitem/hold_test.go`, `flai/internal/itemedit/claim_test.go`, and `flai/internal/check/items_test.go`, which reproduce the hold, the grown claim, and `wip.overlap` with no `claims.shared`; `flai/internal/taskdone/taskdone.go` (`tell`) and its test.
- Design: `design/system/workflow.md` § Branches and collisions (the Shared paths item and the task-close Tell step), `design/system/project-manifest.md` (the `claims.shared` item), `docs/operators/settings.md` (the `claims.shared` row), and `docs/users/flai.md` § Shared paths.
- Criteria: `design/issues/I-0432-a-project-that-lists-no-shared-paths-gets-overlap-conversations-on-design.md` and `design/issues/summary.md`, which `flai issue close` writes.
- `flai touches suggest` listed nothing: the story declared no touches to start from.

Folder touch kept: `design/adrs`. The story adds one ADR whose number and slug no task can name until it is written. The folder is inside `claims.shared` here, so it holds no story.

No `after`: the story reads no other open story's output.

Figures:

- Forecast: flai gave 2m, from 2 criteria and 0 touches at 48 s per unit of size. Raised to 2h30m: an ADR, four design and docs edits, a built-in shared set, and tests at four overlap sites and the task-close notice. Delivery 2026-11-29T17:00:00Z, third in the pull order behind stories in progress.
- Cost of delay value: 75 USD a week stands, as `flai cod` worked it from the operator's input. 30m lost per 168h cycle, at 150 USD an hour, one cycle a week.

### Accepted by the orchestrator

- Verified: dfc0bf5dc3229f5f30d525918c1ae09da8f995d3
- At: 2026-11-29T10:04:12Z

Verdict: pass at dfc0bf5dc3229f5f30d525918c1ae09da8f995d3
- 1: flai/internal/manifest/shared.go, flai/internal/manifest/shared_test.go, flai/internal/workitem/hold.go, flai/internal/workitem/hold_test.go, flai/internal/check/items_test.go, flai/internal/itemedit/claim_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/shared.go, flai/internal/mcpserver/shared.go
- 2: design/issues/I-0432-a-project-that-lists-no-shared-paths-gets-overlap-conversations-on-design.md, design/issues/summary.md
