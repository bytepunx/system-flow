---
id: S-0997
type: story
nature: feature
title: An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:07:13Z
updated: 2026-12-29T21:29:52Z
transitions: []
tags: [cli, template, conventions]
topics: [cli, template, conventions]
touches: [design/adrs/README.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 479
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 90
          output: 18724
          cache_read: 2780144
          cache_write: 114424
          cost: 1.8462
    - kind: orchestrator
      seconds: 93
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 39
          output: 239
          cache_read: 1224190
          cache_write: 171575
          cost: 0.5111
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3454
          cost: 0.0065
forecast:
  duration: 45m
  delivery: 2026-12-30T03:49:00Z
  basis: "Its own forecast of 45m; 5th in the pull order with an in-progress limit of 4, behind S-1014, S-1067, S-1071, S-1078, S-1073, S-0241, S-1080 and S-1068."
  by: flai
  at: 2026-12-29T21:29:52Z
finalized:
  by: alex
  at: 2026-12-23T00:40:10Z
---
# S-0997 An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator

## Goal

Before any code reads a story role file, one accepted ADR settles what the file is, so that every later story of E-0040 builds to one format. It makes the story's agent, the explorer, and the verifier built-in role files in ADR-0207's format, refining ADR-0207, ADR-0236, ADR-0250, and ADR-0060, and it settles the six choices in E-0040's Notes with the operator.

## Acceptance criteria

- [ ] An accepted ADR fixes the story role file, `design/workflows/roles/story.md`: its front matter fields with their types, meanings, and allowed values, as ADR-0207 §2 does for a strategic role, and its body as the definition's prompt with the baseline marker and `## Project additions`
- [ ] It names every situation `flai serve` starts or resumes a story's agent in (first start, restart, automatic restart, restart after a usage limit, a thread answered, a message from another story, sent back by flai, sent back by hand, commit-only, a formula instance, in a container or on the host), and the fields each template renders over
- [ ] It fixes the sub-agent role files, `explore.md` and `verify.md`, where their generated definitions go, and how the story role names the sub-agents it may hand work to
- [ ] It names the vocabularies flai implements for the story role's grants, triggers, and task loop, and the guard's floor that no file loosens
- [ ] It says how a story role is chosen for a story, how `flai upgrade` treats the story role and sub-agent files, and that a story changing them is accepted by the operator alone
- [ ] Each of the six choices in E-0040's Notes is settled with the operator on a thread on this story, and the ADR records the answer and the alternatives
- [ ] It says that a project with no story role file runs the baseline flai carries, which renders today's prompts byte for byte
- [ ] `design/workflows/roles/README.md`, here and in the template, names the story role and its sub-agents and links the ADR

## Tasks
- T-4224 Write the ADR, proposed, that makes the story's agent and its sub-agents built-in role files
- T-4225 Settle the ADR's six choices with the operator and accept it
- T-4226 The roles README names the story role and its sub-agents and links the accepted ADR

## Notes

- The epic's Notes list the choices and the recommendation for each. The vocabularies are lists flai implements, as a role file's conditions are (`flai/internal/roles/conditions.go`), not an expression language.
- Today `roles.ReservedRoles` refuses `role: story`, `explore`, and `verify`, and `roles.ReservedNames` refuses `explorer` and `verifier` (`flai/internal/roles/roles.go`). The ADR says which of them a built-in file may now use.
- Today only `design/workflows/board.md` is operator-only in code (`flai/internal/preview/accept.go`, `flai/internal/mergequeue/eligible.go`, `flai/internal/docedit/docedit.go`). The ADR says whether the rule covers the story role and sub-agent files alone or the whole roles folder.

### Planning

- Revisited on 2026-12-29 by planner-E-0040, against main since 2026-12-23. The touches, the three tasks, and no `after` stand. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
  - T-4224 now names what the ADR must settle beyond the epic's list: three more starts of a story's agent (ADR-0401 §3, ADR-0407 §3, and S-1061's send back on a reply), the review of the diff before review (ADR-0405), the evidence at the head (ADR-0404), and the operator's waivers (ADR-0379). Criterion 2 says every situation, so it covers the new ones.
  - Choice 2 now asks whether the operator-only rule covers every file under `design/workflows/`, as I-0514 asks.
  - The last ADR is ADR-0408, and S-1078's branch holds ADR-0409.
- Touches, all files, unchanged on the second revisit (2026-12-23):
  - `design/adrs/README.md`: co-change. `flai adr new` and `flai adr accept` write the index again.
  - `design/workflows/roles/README.md` and its template copy: design (criterion 8).
  - `template/CHANGELOG.md`: co-change (7%). The template's README changes, so the template's changelog takes a line under `## Unreleased`.
  - No folder touch on `design/adrs`. The ADR file takes the number `flai adr new` gives it when the story runs (the last is ADR-0400 today). ADR-0207, ADR-0236, ADR-0250, and ADR-0060 do not change: the new ADR names them in `refines`.
  - Left out from `flai touches suggest`: `docs/users/flai.md` (28%), `flai-cli.md` (27%), the operator guides, `strategic-agents.md`, `work-management.md`, and the rest of `design/system/`. They describe what is built, and the stories that build it change them. `flai/internal/harness/harness.go` (4%) is read for the situations, not changed.
  - The roles folder now also holds `merger.md` (S-1018). It is a strategic role and changes nothing here; the README's new section sits beside its entry.
- No `after`: the story reads no other story's output.
- Tasks: T-4224 (the ADR, proposed), then T-4225 (the operator's answers and the acceptance), then T-4226 (the README). One task per layer: each reads the one before. Revisited twice by planner-S-0997: all three stand as written.
- Forecast 45m, over the 21m `flai forecast` gives for size 12 (101 s per unit over only 6 stories in the medium band). The ADR settles as much as ADR-0207 or ADR-0301, whose story S-0736 was forecast 45m, and T-4225 rewrites it after the operator's answers. flai's replan keeps the delivery.
- Cost of delay: no value yet. `flai cod` still refuses: neither S-0997 nor E-0040 has inputs. TH-1527 has asked the operator for them on the epic since 2026-12-17, with `time_lost_per_cycle: 10h` recommended; the plan's thread on S-0997 asks again.
