---
id: S-0997
type: story
nature: feature
title: An ADR makes the story's agent and its sub-agents built-in role files, and settles the epic's six choices with the operator
status: in-progress
parent: E-0040
owner: alex
created: 2026-12-17T21:07:13Z
updated: 2027-01-02T11:38:59Z
transitions:
  - to: ready
    at: 2027-01-02T09:13:41Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T11:38:59Z
    by: agent-S-0997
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
      seconds: 714
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 90
          output: 18724
          cache_read: 2780144
          cache_write: 114424
          cost: 1.8462
        - model: claude-opus-5-6
          input: 42
          output: 21074
          cache_read: 2949140
          cache_write: 177197
          cost: 2.4291
    - kind: orchestrator
      seconds: 304
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 39
          output: 239
          cache_read: 1224190
          cache_write: 171575
          cost: 0.5111
        - model: claude-opus-5-6
          input: 47
          output: 298
          cache_read: 1944121
          cache_write: 439927
          cost: 3.026
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3454
          cost: 0.0065
cost_of_delay:
  value: 30.88
  by: planner-E-0040
  at: 2027-01-02T09:11:48Z
forecast:
  duration: 21m
  delivery: 2027-01-02T14:27:00Z
  basis: "Its own forecast of 21m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2027-01-02T11:38:52Z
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

- Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new. The touches, the three tasks, the forecast, and no `after` stand. T-4224 gained a section of Notes: the starts and variations `Prompt` gained since 2026-12-29 (ADR-0418, ADR-0428, ADR-0432, ADR-0433, ADR-0436), and the answers the delegate confirmed on TH-1531, TH-1534, TH-1536, and TH-1721. T-4225 says how a decision of the delegate counts toward criterion 6.
- Revisited on 2026-12-29 by planner-S-0997, its third pass, after planner-E-0040's of the same day. The touches, the three tasks, and no `after` stand. The forecast goes down to 21m. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
- What the ADR must settle beyond the epic's list:
  - T-4224's Work, from planner-E-0040: three more starts of a story's agent (ADR-0401 §3, ADR-0407 §3, and S-1061's send back on a reply), the review of the diff (ADR-0405), the evidence at the head (ADR-0404), the operator's waivers (ADR-0379), and I-0514's question of whether the operator-only rule covers every file under `design/workflows/`.
  - T-4224's Notes, from this pass: the starts and variations in `harness.Prompt` that neither the Work nor criterion 2 names, and the points S-0998, S-0999, S-1001, S-1002, S-1003, and S-1005 assume the ADR decides. One is new: what runs when a project's `story.md` does not parse. A strategic role then runs the baseline (`roles.Builtin`), which could grant more than the project's file does.
  - Criterion 2 says every situation, so it covers all of them.
  - TH-1721, on S-1005, asks who may change which role works a story. The delegate confirmed on 2027-01-02 that the operator alone does, and T-4224 has it under choices 3 and 4.
- Touches, all files:
  - `design/adrs/README.md`: declared, and co-change. `flai adr new` and `flai adr accept` write the index again.
  - `design/workflows/roles/README.md` and its template copy: declared, and design (criterion 8).
  - `template/CHANGELOG.md`: declared, and co-change. The template's README changes, so the changelog takes a line under `## Unreleased`.
  - No folder touch on `design/adrs`. The ADR file takes the number `flai adr new` gives it when the story runs, and `--commit` adds it to the touches. The ADRs it refines do not change: the new one names them in `refines`.
  - Left out from `flai touches suggest`: `docs/users/flai.md` (27%), `design/system/flai-cli.md` (26%), and the other guides, designs, and conventions (10% or less). They describe what is built, and the stories that build it change them. `flai/internal/harness/harness.go` (4%) is read for the situations, not changed.
- No `after`: the story reads no other story's output. TH-1721's answer is an input to it, not a story's output.
- Tasks, one per layer, since each reads the one before: T-4224 (the ADR, proposed), T-4225 (the operator's answers and the acceptance), T-4226 (the README). This pass added Notes to T-4224 and T-4225 and changed no title, Work, or Done when.
- Forecast 21m, as `flai forecast` gives it for size 12 (101 s per unit over 6 done feature stories in the medium band). The earlier 45m rested on S-0736's forecast, not on what it took. The eight ADR stories done so far took this much agent time, each less than its forecast:
  - S-0576 11m, S-0659 10m, S-0733 12m, S-0736 11m
  - S-0883 6m, S-1008 15m, S-1015 7m, S-1030 30m
- Delivery 2027-01-02T13:13Z is flai's playout of the pull order. It counts no wait for the answers in T-4225.
- Cost of delay 30.88 USD a week: its 21m of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527). Each share follows the forecast, so the eleven stories rank alike under `wsjf`. This one alone can start: the other ten wait for it, directly or through each other.
