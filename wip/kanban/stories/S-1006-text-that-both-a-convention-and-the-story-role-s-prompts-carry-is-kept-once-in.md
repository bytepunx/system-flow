---
id: S-1006
type: story
nature: improvement
title: Text that both a convention and the story role's prompts carry is kept once, in the convention or in the role's body
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:10:16Z
updated: 2026-12-24T22:49:07Z
transitions: []
tags: [template, conventions]
topics: [template, conventions, cli]
touches: [flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, flai/internal/harness/prompt_golden_test.go, flai/internal/harness/testdata, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/continuous-improvement.md, template/root/design/conventions/continuous-improvement.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/conventions/git.md, template/root/design/conventions/git.md, design/conventions/tooling.md, template/root/design/conventions/tooling.md, design/conventions/session-start.md, template/root/design/conventions/session-start.md, design/conventions/decisions.md, template/root/design/conventions/decisions.md, design/conventions/code-quality.md, template/root/design/conventions/code-quality.md, template/CHANGELOG.md]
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
      seconds: 540
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 106
          output: 23196
          cache_read: 4108379
          cache_write: 163273
          cost: 2.5922
    - kind: orchestrator
      seconds: 88
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 51
          output: 392
          cache_read: 1681381
          cache_write: 293210
          cost: 0.7227
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 54m
  delivery: 2026-12-25T13:01:00Z
  basis: "Its own forecast of 54m; 19th in the pull order with an in-progress limit of 4, behind S-1014, S-1036, S-1039, S-1041, S-0241, S-1042, S-1043, S-1044, S-1045, S-1046, S-1047, S-1056, S-1057, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004 and S-1005."
  by: flai
  at: 2026-12-24T22:49:07Z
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

## Notes

- The prompt's rules come from `rules`, `closeTasks`, and `delegation` in today's `flai/internal/harness/harness.go`, which S-0998 moves into `story.md`. The conventions that state the same rules are `work-management.md` (criteria, threads, the close-out), `continuous-improvement.md` (issues), and `delegation.md` (sub-agents).
- A convention reaches the story's agent through its pack, which `flai prime` fits to a budget; the prompt reaches it whole. The table says which place a rule is kept in with that in mind.

### Planning

- Revisited by planner-S-1006 on 2026-12-23: touches, `after`, and both tasks stand. Since the first plan, `harness.go` changed only for the merger (S-1018, S-1027), and `work-management.md` only in its overlapped rule (S-1013); none of it is a rule the story agent's prompt and a convention both carry.
- Touches, all files but one folder:
  - `baseline/story.md` and its template and repository copies: declared, from design. The prompt's rules.
  - `flai/internal/harness/prompt_golden_test.go` and `flai/internal/harness/testdata/`: declared, from layout. The golden prompts S-0998 records, written again. The folder is kept as a folder touch: S-0998 names its files when it runs, one per situation, so no task here can name them yet.
  - `design/conventions/work-management.md`, `continuous-improvement.md`, `delegation.md`, and their template copies: declared, from design. Each loses or keeps the rule as the table says.
  - `design/conventions/git.md`, `tooling.md`, `session-start.md`, `decisions.md`, `code-quality.md`, and their template copies: added by planner-S-1006, from layout. A search of the conventions for the prompt's phrases finds each carries one of its rules: `git.md` closing a task with `flai task done`, `flai stream sync`, and never rebasing by hand (`closeTasks`); `tooling.md` `flai test` on the changed paths and `flai stream state` (`delegation`, `rules`); `session-start.md` "a brief is not the document" and `flai stream state` (the prompt's opening); `decisions.md` `flai adr new --commit` (`rules`); `code-quality.md` never handing the close-out to a sub-agent and `permission_prompt` (`delegation`). The table decides which of them change; `flai task done` drops any the branch leaves alone. The revisit's search found the same eight and no other.
  - `template/CHANGELOG.md`: co-change (63% when planned for E-0040). The template's conventions and `story.md` change.
  - Left out from `flai touches suggest`: `docs/users/flai.md` and `design/system/flai-cli.md` (43% to 49%), which describe commands this story does not change; `design/system/strategic-agents.md` and `strategic-agents.md` (16% to 17%), which hold the strategic roles' rules, not the story prompt's; `docs/operators/`, `template/template.yaml`, `workflow.md`, `project-manifest.md` (14% to 19%), which no moved rule reaches; `harness.go` and `harness_test.go` (10% to 11%), which hold no prompt text once S-0998 lands. `design-system.md` names the verifier and `documentation.md` the rebase, but neither carries a rule of the prompt, so both are left out.
- `after`: S-0998. This story reads the baseline `story.md` and the golden prompts S-0998 writes, and changes both. `flai check` warns `wip.after-hub` on S-0998; this `after` is one it keeps.
- Tasks: T-4264 (the table and the moves), then T-4265 (the golden prompts recorded again over T-4264's baseline). One task holds every move, since each changes the baseline `story.md`. TH-1538 proposes that T-4264's Work name the five added conventions too; the orchestrator recommends yes, and the edit waits for the operator's confirmation, since planner-E-0040 wrote the task.
- Forecast 54m, as `flai forecast` gives it for size 27 (118 s per unit over 241 done improvement stories in the large band). Kept: the template copies double the touch count without doubling the work, but reading eight conventions against the prompt's rules, `work-management.md` among them, is work the size does not count, and the two roughly cancel. The delivery is flai's 16:27 playout from today's pull order, 12th behind S-1028 now too.
- Cost of delay: no value yet. `flai cod S-1006` still finds no inputs on the story or on E-0040; TH-1527 has asked the operator for them on the epic since 2026-12-17, with `time_lost_per_cycle: 10h` recommended. Once they are set, this story's value is its share of E-0040's by forecast.
