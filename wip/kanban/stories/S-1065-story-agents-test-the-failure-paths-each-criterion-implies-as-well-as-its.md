---
id: S-1065
type: story
nature: improvement
title: Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them
status: backlog
parent: E-0045
owner: alex
created: 2026-12-24T17:02:46Z
updated: 2026-12-24T17:52:37Z
transitions: []
tags: [conventions, template]
topics: [testing, acceptance, strategic-agents]
touches: [design/conventions/code-quality.md, template/design/conventions/code-quality.md, design/conventions/work-management.md, template/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/design/conventions/strategic-agents.md, design/workflows/roles, template/root/design/conventions/code-quality.md, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, flai/internal/mcpserver/prime_test.go, template/CHANGELOG.md]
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
    - kind: orchestrator
      seconds: 29
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 14
          output: 113
          cache_read: 451689
          cache_write: 53862
          cost: 0.1922
draft: true
forecast:
  duration: 45m
  delivery: 2026-12-25T16:18:00Z
  basis: "Its own forecast of 45m; 39th in the pull order with an in-progress limit of 4, behind S-1014, S-1034, S-1035, S-0241, S-1036, S-1038, S-1039, S-1040, S-1041, S-1042, S-1043, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1056, S-1057, S-1060, S-1061, S-1062, S-1063 and S-1064."
  by: flai
  at: 2026-12-24T17:52:37Z
---
# S-1065 Story agents test the failure paths each criterion implies as well as its success path, and the planner and reviews name them

## Goal

The automated tests a story adds cover how its behaviour fails as well as how it succeeds. S-1032's tests covered only a passing run record. The orchestrator's review found that a failed close-out showed as Done and that a kluster run failing before it writes a record was followed forever (TH-1623), and neither failure had a test.

## Acceptance criteria

- [ ] `design/conventions/code-quality.md` and its template copy say that each behaviour a story adds or changes gets tests for its failure paths as well as its success path. The failure paths include an error or a refusal returned, a record or file missing, a dependency failing or timing out, an input out of range, and work that ends without the result it waits for. A suite that covers only the passing case does not meet a criterion about that behaviour.
- [ ] The planner's role file under `design/workflows/roles/`, and `strategic-agents.md`, have the planner write into each task that changes behaviour the failure cases its tests cover, beside the success case.
- [ ] `work-management.md` and its template copy have the story's agent check, before it ticks a criterion, that the tests for it cover its failure paths. The orchestrator's review in `strategic-agents.md` reports a missing failure-path test as a finding against the criterion it bears on.
- [ ] The convention gives S-1032 as its worked example: a followed run that fails must show failed, and a job that ends without writing its record must end the follow.
- [ ] A test proves that the rule reaches the story's agent, the planner, and the verifier in their prime packs.

## Tasks
- T-4534 code-quality.md and its template copy require failure-path tests beside the success path, with S-1032 as the worked example
- T-4535 The planner's role file and strategic-agents.md have the planner name each task's failure cases, and the orchestrator's review report a missing one
- T-4536 work-management.md and its template copy have the story's agent check a criterion's failure-path tests before it ticks it
- T-4537 A test proves the failure-path rule reaches the story's agent, the planner, and the verifier in their prime packs, and the template's changelog names it

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 5). See E-0045's Notes.

`code-quality.md` already says that new or changed behaviour gets a test that fails without it, and that a fixed bug gets a test that reproduces it. It says nothing about failure paths. S-1064 adds the verifier review before review, which this story's rule feeds.

### Planning

Planned by planner-E-0045 on 2026-12-24.

What the files say today:

- `design/conventions/code-quality.md` § Rules says new or changed behaviour gets a test that fails without it. Its `roles` are `story`, `verify`, and `analyze`, so it reaches the story's agent and the verifier, not the planner. The planner reads `strategic-agents.md` § As the planner and its role file, so the rule reaches it there (criterion 2).
- The planner's role file has three copies that change together: `design/workflows/roles/planner.md`, the template's `template/root/design/workflows/roles/planner.md`, and the baseline flai carries, `flai/internal/roles/baseline/planner.md`.
- `TestPrimeOnThisRepository` (`flai/internal/mcpserver/prime_test.go`) primes packs on this repository, so criterion 5's test can sit beside it.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `design/conventions/code-quality.md`, `work-management.md`, `strategic-agents.md` | Declared. |
| `design/workflows/roles` | Declared, a folder. Kept because the story declared it. Its tasks name `planner.md`, which replaces it in the story's claim (ADR-0096). |
| `template/design/conventions/code-quality.md`, `work-management.md`, `strategic-agents.md` | Declared. No such paths exist: the template's copies are under `template/root/design/conventions/`, added below. Kept since the story declared them. The plan thread proposes dropping them. |
| `template/root/design/conventions/code-quality.md`, `work-management.md`, `strategic-agents.md` | Co-change, 40% and 31% for the last two. The template's copies. |
| `design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, `flai/internal/roles/baseline/planner.md` | Design and co-change. Criterion 2's role file and the two copies that follow it. |
| `flai/internal/mcpserver/prime_test.go` | Layout. Criterion 5. |
| `template/CHANGELOG.md` | Co-change, 56%. A template change takes a changelog line. |

No folder touch beyond the declared one. Write each convention change as a bullet of its own: S-1061, S-1062, S-1064, and S-1067 also change `work-management.md` or `strategic-agents.md`, and S-1067 also changes the planner's role file.

`after`: none. The rule does not read S-1064's verifier review. It feeds it.

Figures:

- Forecast 45m, raised from `flai forecast`'s 26m at size 12 (5 criteria, 7 touches). The plan names 15 touches, nearly all of them markdown copies that change together, and one test.
- Cost of delay: none yet. Neither this story nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, on the epic.
