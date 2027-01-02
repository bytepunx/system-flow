---
id: S-1006
type: story
nature: improvement
title: Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:10:16Z
updated: 2027-01-02T11:01:45Z
transitions: []
tags: [template, conventions]
topics: [template, conventions, cli, harness]
touches: [flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, flai/internal/harness/prompt_golden_test.go, flai/internal/harness/testdata, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/continuous-improvement.md, template/root/design/conventions/continuous-improvement.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/conventions/git.md, template/root/design/conventions/git.md, design/conventions/tooling.md, template/root/design/conventions/tooling.md, design/conventions/session-start.md, template/root/design/conventions/session-start.md, design/conventions/decisions.md, template/root/design/conventions/decisions.md, design/conventions/code-quality.md, template/root/design/conventions/code-quality.md, template/CHANGELOG.md, flai/internal/harness/harness_test.go, flai/internal/harness/container_test.go, design/system/agent-context.md, design/system/workflow-agents.md]
after: [S-0998]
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
      seconds: 796
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 106
          output: 23196
          cache_read: 4108379
          cache_write: 163273
          cost: 2.5922
        - model: claude-opus-5-6
          input: 38
          output: 21524
          cache_read: 2794742
          cache_write: 189942
          cost: 2.5091
    - kind: orchestrator
      seconds: 202
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 51
          output: 392
          cache_read: 1681381
          cache_write: 293210
          cost: 0.7227
        - model: claude-opus-5-6
          input: 26
          output: 222
          cache_read: 1046863
          cache_write: 211306
          cost: 1.5958
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
cost_of_delay:
  value: 154.41
  by: planner-E-0040
  at: 2027-01-02T09:13:02Z
forecast:
  duration: 1h45m
  delivery: 2027-01-03T03:22:00Z
  basis: "Its own forecast of 1h45m; 19th in the pull order with an in-progress limit of 2, behind S-1115, S-1240, S-1152, S-0997, S-1148, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004 and S-1005."
  by: flai
  at: 2027-01-02T11:01:45Z
finalized:
  by: alex
  at: 2026-12-23T00:39:45Z
---
# S-1006 Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body

## Goal

Each rule the story's agent follows is written once. Today the story agent's prompt repeats rules the conventions also state, such as recording issues, ticking criteria, asking on threads, and handing work to sub-agents. Once the prompt is the baseline `story.md` (S-0998), each such rule is kept in one place, the convention or the role's body, and the other points at it, so that a project changes it in one file.

## Acceptance criteria

- [ ] A table in this story's Notes lists each rule the baseline `story.md` and a convention both carry, with the place it is kept and why
- [ ] Each rule in the table is kept once; the other place names where it is kept, or drops it where the agent already reads that place in its pack
- [ ] The baseline `story.md` and each changed convention are changed in the template and here alike, and the baseline tests pass
- [ ] The golden prompts of S-0998 are recorded again, and the review of their diff shows only the rules the table moves
- [ ] `flai check --strict` and the markdown lint pass

## Tasks
- T-4264 List each rule the baseline story.md and a convention both carry, and keep each in one place
- T-4265 The golden prompts are recorded again, and their diff shows only the rules the table moved
- T-4654 The prompt tests and the design follow each rule the table moved

## Notes

- The prompt's rules come from `rules`, `closeTasks`, and `delegation` in today's `flai/internal/harness/harness.go`, which S-0998 moves into `story.md`. The conventions that state the same rules are `work-management.md` (criteria, threads, the close-out), `continuous-improvement.md` (issues), and `delegation.md` (sub-agents).
- A convention reaches the story's agent through its pack, which `flai prime` fits to a budget; the prompt reaches it whole. The table says which place a rule is kept in with that in mind.

### Planning

- Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new. The three tasks, the touches, the forecast, and the `after` stand. Since 2026-12-29 the prompt and `work-management.md` both gained what a decision of the delegate means to the agent (ADR-0433) and when the review of the diff runs (ADR-0416), so T-4264 lists those rules too.
- Revisited on 2026-12-29 by planner-S-1006, after planner-E-0040's pass of the same day. T-4264, T-4265, and the `after` stand. This pass adds T-4654, four touches, and the topic `harness`, and raises the forecast. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
- Found on this pass: no task kept the prompt's own tests passing. The earlier plans left `harness_test.go` out as holding no prompt text once S-0998 lands. It holds none, but it asserts the prompt's rules by their phrases, in tests such as `TestThePromptSaysHowCriteriaAreTicked`, and S-0998 keeps those tests. Each rule dropped from the prompt fails them. T-4654 moves them with the rules.
- On the second note above: all eight conventions reach the story's agent whole, since flai never cuts a convention's `all` sections to fit the budget. The budget is therefore no reason to keep a rule in the prompt. A rule that holds in one situation only is, such as the container's. T-4264's Notes say which.
- Since 2026-12-23 the prompt and the conventions both gained the verifier's review (ADR-0405), the evidence on a tick (ADR-0404), and how a waiver is asked (ADR-0408). They are in `work-management.md` and `delegation.md`, which the touches name already. T-4264's Work names them, and all eight conventions, as TH-1538 proposed.
- Touches, all files but one folder:
  - `baseline/story.md` and its template and repository copies: declared, from design. The prompt's rules.
  - `flai/internal/harness/prompt_golden_test.go` and `flai/internal/harness/testdata/`: declared, from layout. The golden prompts S-0998 records, written again. The folder is kept as a folder touch: S-0998 names its files when it runs, one per situation, so no task here can name them yet.
  - `design/conventions/work-management.md`, `continuous-improvement.md`, `delegation.md`, and their template copies: declared, from design. Each loses or keeps the rule as the table says.
  - `design/conventions/git.md`, `tooling.md`, `session-start.md`, `decisions.md`, `code-quality.md`, and their template copies: from layout, added on 2026-12-17. Each carries one of the prompt's rules: `git.md` closing a task with `flai task done`, `flai stream sync`, and never rebasing by hand (`closeTasks`); `tooling.md` `flai test` on the changed paths and `flai stream state` (`delegation`, `rules`); `session-start.md` "a brief is not the document" and `flai stream state` (the prompt's opening); `decisions.md` `flai adr new --commit` (`rules`); `code-quality.md` never handing the close-out to a sub-agent and `permission_prompt` (`delegation`). The table decides which of them change; `flai task done` drops any the branch leaves alone.
  - `flai/internal/harness/harness_test.go`: layout, added on this pass, and co-change (11%). It asserts the prompt's rules by their phrases.
  - `flai/internal/harness/container_test.go`: layout, added on this pass. It asserts how the prompt closes a task, in a container and on the host.
  - `design/system/agent-context.md`: design, added on this pass. Its section on waiting for a sub-agent says the start prompt and `delegation.md` both carry that rule.
  - `design/system/workflow-agents.md`: design, added on this pass. Its section on the story's agent says what the prompt's rules name.
  - `template/CHANGELOG.md`: co-change (63% when planned for E-0040). The template's conventions and `story.md` change.
  - Left out from `flai touches suggest`: `docs/users/flai.md` and `design/system/flai-cli.md` (46% and 40%), which describe commands this story does not change; `design/system/strategic-agents.md` and the convention `strategic-agents.md` (15% to 16%), which hold the strategic roles' rules, not the story prompt's; `docs/operators/`, `template/template.yaml`, `workflow.md`, `project-manifest.md`, `docs/users/flai-reference.md` (12% to 18%), which no moved rule reaches; `harness.go` (10%), which holds no prompt text once S-0998 lands. `design-system.md` names the verifier and `documentation.md` the rebase, but neither carries a rule of the prompt, so both are left out.
- `after`: S-0998. This story reads the baseline `story.md` and the golden prompts S-0998 writes, and changes both. `flai check` warns `wip.after-hub` on S-0998; this `after` is one it keeps.
- Tasks, in two layers: T-4264 (the table and the moves), then T-4265 (the golden prompts recorded again) and T-4654 (the prompt tests and the design) together, sharing no path. One task holds every move, since each changes the baseline `story.md`.
- Forecast 1h45m, over the 1h5m `flai forecast` gives for size 31 (125 s per unit over 271 done improvement stories in the large band). S-1069 changed one rule in the prompt, its tests, and two conventions, and took 1h52m of agent time against a forecast of 42m. This story weighs every shared rule across eight conventions, but writes no new behavior. It was 1h before T-4654.
- Delivery 2027-01-02T23:23Z is the playout of flai plus the time added. It counts no wait for the operator.
- Cost of delay 154.41 USD a week: its 1h45m of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527).
