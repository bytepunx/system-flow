---
id: S-1065
type: story
nature: improvement
title: Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them
status: done
parent: E-0045
owner: alex
created: 2026-12-24T17:02:46Z
updated: 2026-12-29T19:05:21Z
transitions:
  - to: ready
    at: 2026-12-28T20:09:47Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T02:04:38Z
    by: agent-S-1065
  - to: review
    at: 2026-12-29T02:45:45Z
    by: agent-S-1065
  - to: validate
    at: 2026-12-29T06:20:26Z
    by: flai
  - to: in-progress
    at: 2026-12-29T06:20:39Z
    by: flai
  - to: review
    at: 2026-12-29T18:05:19Z
    by: agent-S-1065
  - to: in-progress
    at: 2026-12-29T18:41:23Z
    by: alex
  - to: review
    at: 2026-12-29T19:01:19Z
    by: agent-S-1065
  - to: validate
    at: 2026-12-29T19:04:23Z
    by: flai
  - to: done
    at: 2026-12-29T19:05:21Z
    by: orchestrator
blocked:
  - from: 2026-12-29T06:22:29Z
    until: 2026-12-29T06:22:36Z
    reason: awaiting the operator on TH-1699
  - from: 2026-12-29T06:24:05Z
    until: 2026-12-29T06:29:33Z
    reason: awaiting the operator on TH-1697
  - from: 2026-12-29T06:29:43Z
    until: 2026-12-29T17:24:13Z
    reason: "awaiting a published flai newer than 1.136.1 on the host (TH-1699; S-1076 and TH-1700 come first, per the orchestrator on TH-1697)"
tags: [conventions, template]
topics: [testing, acceptance, strategic-agents]
touches: [design/conventions/code-quality.md, design/conventions/work-management.md, design/conventions/strategic-agents.md, design/workflows/roles, template/root/design/conventions/code-quality.md, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, flai/internal/mcpserver/prime_test.go, template/CHANGELOG.md, design/system/strategic-agents.md, design/system/conventions.md, design/system/workflow.md, design/issues/I-0575-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md, design/issues/summary.md, design/issues/I-0566-flai-check-finds-item-unknown-field-outside-the-story-at-close-out.md, design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6381
  priced_by: harness
  turns:
    - day: 2026-12-29
      ceremony: 7
      work: 124
  subagents:
    - type: verifier
      runs: 1
      calls: 8
      cost: 0.3535
      last: 2026-12-29T18:03:46Z
  models:
    - model: claude-opus-5-5
      input: 3429
      output: 64193
      cache_read: 25688874
      cache_write: 945548
      cost: 13.9997
    - model: claude-sonnet-5-6
      input: 20
      output: 6266
      cache_read: 499742
      cache_write: 96322
      cost: 0.3535
  strategic:
    - kind: orchestrator
      seconds: 449
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 14
          output: 113
          cache_read: 451689
          cache_write: 53862
          cost: 0.1922
        - model: claude-opus-5-6
          input: 76
          output: 678
          cache_read: 3091175
          cache_write: 521829
          cost: 4.1523
        - model: claude-sonnet-5-6
          input: 36
          output: 186
          cache_read: 856919
          cache_write: 149953
          cost: 0.5219
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: orchestrator
    at: 2026-12-28T20:07:45Z
  value: 37.5
  by: system-flow
  at: 2026-12-28T20:07:58Z
forecast:
  duration: 41m
  delivery: 2026-12-29T02:10:00Z
  basis: "Its own forecast of 41m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1056, S-1057 and S-1076."
  by: flai
  at: 2026-12-29T01:13:47Z
finalized:
  by: orchestrator
  at: 2026-12-28T20:09:15Z
evidence:
  - criterion: "`design/conventions/code-quality.md` and its template copy say that each behaviour a story adds or changes gets tests for its failure paths as well as its success path. The failure paths include an error or a refusal returned, a record or file missing, a dependency failing or timing out, an input out of range, and work that ends without the result it waits for. A suite that covers only the passing case does not meet a criterion about that behaviour."
    commit: 6ea05a0b7e81424a35fca3cf58c7c6dc0facb3f5
    files: [design/conventions/code-quality.md, template/root/design/conventions/code-quality.md]
    test: "close-out at 6ea05a0 passed every step (markdown, template, integration, smoke); verifier review: met, code-quality.md:41-46"
    by: agent-S-1065
    at: 2026-12-29T19:01:02Z
  - criterion: "The planner's role file under `design/workflows/roles/`, and `strategic-agents.md`, have the planner write into each task that changes behaviour the failure cases its tests cover, beside the success case."
    commit: 6ea05a0b7e81424a35fca3cf58c7c6dc0facb3f5
    files: [design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md]
    test: "TestTheFailurePathRuleReachesItsAgentsOnThisRepository plan pack and TestBaselineIsTheTemplatesRoles passed in the close-out at 6ea05a0; verifier review: met"
    by: agent-S-1065
    at: 2026-12-29T19:01:02Z
  - criterion: "`work-management.md` and its template copy have the story's agent check, before it ticks a criterion, that the tests for it cover its failure paths. The orchestrator's review in `strategic-agents.md` reports a missing failure-path test as a finding against the criterion it bears on."
    commit: 6ea05a0b7e81424a35fca3cf58c7c6dc0facb3f5
    files: [design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md]
    test: "TestTheFailurePathRuleReachesItsAgentsOnThisRepository story pack passed in the close-out at 6ea05a0; verifier review: met, work-management.md:53, strategic-agents.md:75,78"
    by: agent-S-1065
    at: 2026-12-29T19:01:02Z
  - criterion: "The convention gives S-1032 as its worked example: a followed run that fails must show failed, and a job that ends without writing its record must end the follow."
    commit: 6ea05a0b7e81424a35fca3cf58c7c6dc0facb3f5
    files: [design/conventions/code-quality.md, template/root/design/conventions/code-quality.md]
    test: "close-out at 6ea05a0 passed markdown and template tiers; verifier review: met, code-quality.md:47"
    by: agent-S-1065
    at: 2026-12-29T19:01:02Z
  - criterion: A test proves that the rule reaches the story's agent, the planner, and the verifier in their prime packs.
    commit: 6ea05a0b7e81424a35fca3cf58c7c6dc0facb3f5
    files: [flai/internal/mcpserver/prime_test.go]
    test: TestTheFailurePathRuleReachesItsAgentsOnThisRepository passed in the integration tier of the close-out at 6ea05a0
    by: agent-S-1065
    at: 2026-12-29T19:01:02Z
---
# S-1065 Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them

## Goal

The automated tests a story adds cover how its behaviour fails as well as how it succeeds. S-1032's tests covered only a passing run record. The orchestrator's review found that a failed close-out showed as Done and that a kluster run failing before it writes a record was followed forever (TH-1623), and neither failure had a test.

## Acceptance criteria

- [x] `design/conventions/code-quality.md` and its template copy say that each behaviour a story adds or changes gets tests for its failure paths as well as its success path. The failure paths include an error or a refusal returned, a record or file missing, a dependency failing or timing out, an input out of range, and work that ends without the result it waits for. A suite that covers only the passing case does not meet a criterion about that behaviour.
- [x] The planner's role file under `design/workflows/roles/`, and `strategic-agents.md`, have the planner write into each task that changes behaviour the failure cases its tests cover, beside the success case.
- [x] `work-management.md` and its template copy have the story's agent check, before it ticks a criterion, that the tests for it cover its failure paths. The orchestrator's review in `strategic-agents.md` reports a missing failure-path test as a finding against the criterion it bears on.
- [x] The convention gives S-1032 as its worked example: a followed run that fails must show failed, and a job that ends without writing its record must end the follow.
- [x] A test proves that the rule reaches the story's agent, the planner, and the verifier in their prime packs.

## Tasks
- T-4534 code-quality.md and its template copy require failure-path tests beside the success path, with S-1032 as the worked example
- T-4535 The planner's role file and strategic-agents.md have the planner name each task's failure cases, and the orchestrator's review report a missing one
- T-4536 work-management.md and its template copy have the story's agent check a criterion's failure-path tests before it ticks it
- T-4537 A test proves the failure-path rule reaches the story's agent, the planner, and the verifier in their prime packs, and the template's changelog names it
- T-4569 The strategic agents, conventions, and workflow designs say that failure paths are tested, planned, and reviewed

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 5). See E-0045's Notes.

`code-quality.md` already says that new or changed behaviour gets a test that fails without it, and that a fixed bug gets a test that reproduces it. It says nothing about failure paths. S-1064 adds the verifier review before review, which this story's rule feeds.

### Planning

Planned by planner-E-0045 on 2026-12-24. Revisited by planner-S-1065 on 2026-12-28.

What the files say today:

- `design/conventions/code-quality.md` § Rules says new or changed behaviour gets a test that fails without it. Its `roles` are `story`, `verify`, and `analyze`, so it reaches the story's agent and the verifier, not the planner. The planner reads `strategic-agents.md` § As the planner and its role file, so the rule reaches it there (criterion 2).
- The planner's role file has three copies that change together: `design/workflows/roles/planner.md`, the template's `template/root/design/workflows/roles/planner.md`, and the baseline flai carries, `flai/internal/roles/baseline/planner.md`. They are the same file today. `TestBaselineIsTheTemplatesRoles` fails when the last two differ.
- `TestPrimeOnThisRepository` (`flai/internal/mcpserver/prime_test.go`) primes packs on this repository, so criterion 5's test can sit beside it.

For the story's agent:

- The role file says how to draft tasks in two places: the `start` prompt in its front matter, and step 3 of its body. T-4535 changes both, in each copy.
- The planner's pack holds `strategic-agents.md`, not its role file. So T-4537's test finds the planner's rule in the convention.
- S-1069 now holds the verifier's review before every move to review. It was split from S-1064 on 2026-12-28. Both also change `work-management.md`.
- The verifier's definition needs no change here: its pack loads `code-quality.md` whole, and it checks each criterion against that.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `design/conventions/code-quality.md`, `work-management.md`, `strategic-agents.md` | Declared. |
| `design/workflows/roles` | Declared, a folder. Kept because the story declared it. Its tasks name `planner.md`, which replaces it in the story's claim (ADR-0096). |
| `template/root/design/conventions/code-quality.md`, `work-management.md`, `strategic-agents.md` | Co-change. The template's copies. |
| `design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, `flai/internal/roles/baseline/planner.md` | Design and co-change. Criterion 2's role file and the two copies that follow it. |
| `flai/internal/mcpserver/prime_test.go` | Layout. Criterion 5. |
| `template/CHANGELOG.md` | Co-change. A template change takes a changelog line. |
| `design/system/strategic-agents.md`, `design/system/workflow.md` | Co-change, 17% and 14%, added on 2026-12-28. They describe the planner's tasks, the orchestrator's review, and when a criterion is ticked (T-4569). |
| `design/system/conventions.md` | Design, added on 2026-12-28. Its table says what `code-quality.md` covers (T-4569). |

Dropped, as TH-1636 confirmed: the three touches under `template/design/`, a folder that does not exist.

Not taken: the other paths `flai touches suggest` lists, such as `docs/users/flai.md`, `design/system/flai-cli.md`, and `docs/operators/index.md`. The story adds no command and no setting.

No folder touch beyond the declared one. Write each convention change as a bullet of its own: S-1061, S-1062, S-1063, S-1064, S-1067, and S-1069 also change `work-management.md` or `strategic-agents.md`, and S-1063 and S-1067 also change the planner's role file.

`after`: none. The rule does not read S-1064's evidence or S-1069's verifier review. It feeds them.

Figures:

- Forecast 41m, as `flai forecast` gives it at size 20 (5 criteria, 15 touches). It stands unadjusted, in place of the first plan's 45m: that figure was raised from a forecast at 7 touches, and this one counts all 15. Three touches were dropped and three added, so the size is the same. The work is prose in copies that change together, and one test.
- Cost of delay: 37.50 USD a week, as `flai cod` works it out from the 15m of time lost per cycle set on TH-1668, at `planning.hour_rate` 150. It stands unadjusted. With an input of its own, the story takes no share of the value of E-0045, whose input still waits on TH-1627.
- 2026-12-29T06:20:26Z: moved to validate: approved by orchestrator at 2026-12-29T03:06:40Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
- 2026-12-29T06:20:39Z: moved to in-progress: state job S-1065-20261229T062032Z on entering validate: suite integration failed: flai verify S-1065 --all --suite integration exited 1: verify: S-1065 stopped at check (failed); its output is in /home/alex/git/bytepunx/system-flow/.flai-cache/verify/jobs/S-1065.state.log
- 2026-12-29T18:41:23Z: moved to in-progress: tests must pass before being approved
- 2026-12-29T19:04:23Z: moved to validate: approved by orchestrator at 2026-12-29T19:03:22Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 6ea05a0b7e81424a35fca3cf58c7c6dc0facb3f5
- Lane: S-1065-20261229T190424Z
- Enqueued verified: 6ea05a0b7e81424a35fca3cf58c7c6dc0facb3f5
- At: 2026-12-29T19:05:21Z

Verdict: accept. All five criteria are met at 6ea05a0b7e81424a35fca3cf58c7c6dc0facb3f5, where the close-out passed every step.

- 1: design/conventions/code-quality.md, template/root/design/conventions/code-quality.md
- 2: design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md
- 3: design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md
- 4: design/conventions/code-quality.md, template/root/design/conventions/code-quality.md
- 5: flai/internal/mcpserver/prime_test.go
