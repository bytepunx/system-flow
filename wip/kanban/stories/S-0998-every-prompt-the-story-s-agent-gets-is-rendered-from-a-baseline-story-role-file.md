---
id: S-0998
type: story
nature: feature
title: Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:07:50Z
updated: 2026-12-23T00:40:05Z
transitions: []
tags: [cli, template]
topics: [cli, template, go]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/harness/prompt_golden_test.go, flai/internal/harness/testdata, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/baseline.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/story.md, flai/internal/check/check_roles.go, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/workflow-agents.md, template/CHANGELOG.md]
after: [S-0997]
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
      seconds: 499
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 62
          output: 16282
          cache_read: 2261884
          cache_write: 74232
          cost: 1.3721
    - kind: orchestrator
      seconds: 79
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 193
          cache_read: 1035675
          cache_write: 213443
          cost: 0.454
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3454
          cost: 0.0065
forecast:
  duration: 1h30m
  delivery: 2026-12-23T01:27:00Z
  basis: "Its own forecast of 1h30m; 3rd in the pull order with an in-progress limit of 2, behind S-1014, S-0241 and S-0997."
  by: flai
  at: 2026-12-22T17:47:07Z
finalized:
  by: alex
  at: 2026-12-23T00:40:05Z
---
# S-0998 Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today

## Goal

The story's agent is told what it is told today, but from a file. flai carries a baseline `story.md` in the format S-0997's ADR fixes, the template ships it, and `harness.Prompt` renders every situation from it, computing the fields and holding no prompt text. A test proves the baseline renders today's prompt byte for byte in every situation, so a project with no file sees no change.

## Acceptance criteria

- [ ] Before the change, a test records today's prompt for every situation `harness.Prompt` branches on: first start, started past a hold, begun elsewhere, operator restart, automatic restart, restart after a usage limit, a thread answered, a message from another story, sent back by flai and by hand (resumed and in a new session), commit-only, a formula instance, and each in a container and on the host, with and without sub-agents, shares, and outside folders
- [ ] `flai/internal/roles` parses a story role file in the ADR's format, and `flai check` reports `roles.file` for one whose template does not parse, or names a field or situation the ADR does not list
- [ ] flai embeds `baseline/story.md`, the template ships `design/workflows/roles/story.md`, this repository carries it, and the baseline test holds the embedded copy equal to the template's
- [ ] `harness.Prompt` renders each situation from the project's story role file, else the baseline; `harness.go` computes the fields and holds none of the story agent's prompt text (`rules`, `closeTasks`, `outside`, `instance`, `shared`, `answeredStep`, `delegation`, `startStory`, `takeUp`)
- [ ] The test of criterion 1 passes against the rendered prompts, unchanged
- [ ] A test renders a project's own `story.md` and finds its text in the prompt
- [ ] `design/workflows/roles/README.md`, here and in the template, has a section `## The story role` naming its situations and fields, and `design/system/workflow-agents.md` § Today › The story's agent says the prompt is rendered from the role file

## Tasks
- T-4227 A golden test records today's story agent prompt for every situation Prompt branches on
- T-4228 The roles package parses and checks a story role file, its situations, and its template fields
- T-4229 The baseline story.md holds today's prompt text, embedded in flai, shipped in the template, and carried here
- T-4230 harness.Prompt renders the story agent's prompt from the story role file and holds no prompt text
- T-4231 The roles README describes the story role's situations and fields, and workflow-agents.md says the prompt comes from it

## Notes

- The situations are the branches of `Prompt` in `flai/internal/harness/harness.go` and its `why` switch; the fields come from `Request` in the same file. `roles.StartFields` and `Role.RenderStart` in `flai/internal/roles/start.go` render a strategic role's `start` and are the model.
- `roles.ReservedRoles` refuses `role: story` today (`flai/internal/roles/roles.go`). This story lets the built-in file use it, as the ADR says.
- The container's inner run loads role files from the mounted checkout (`flai/internal/pilot/run.go`); the prompt the outer run passes in is already rendered, so the pilot needs no change unless the ADR says otherwise.

### Planning

- Touches, all files but one folder:
  - `flai/internal/harness/harness.go`, `harness_test.go`: layout. `Prompt` and its helpers, and about 40 prompt tests.
  - `flai/internal/harness/prompt_golden_test.go` and `flai/internal/harness/testdata/`: layout. The test of criterion 1 and its recorded prompts. The folder is kept as a folder touch: the test writes one file per situation, whose names the task cannot know before it lists the situations, and the folder does not exist yet. No other open story touches it but S-1006, which records the prompts again after this story.
  - `flai/internal/roles/roles.go`, `roles_test.go`, `story.go`, `story_test.go`, `baseline.go`, `baseline_test.go`, `baseline/story.md`: layout. The story role's parse, its check, and its embedded baseline beside the five strategic ones.
  - `flai/internal/check/check_roles.go`: layout. Where `roles.file` is reported.
  - `template/root/design/workflows/roles/story.md`, `design/workflows/roles/story.md`: design (criterion 3).
  - `design/workflows/roles/README.md` and its template copy, `design/system/workflow-agents.md`: design (criterion 7). This story writes the README's `## The story role` section; each later story of E-0040 writes its own section.
  - `template/CHANGELOG.md`: co-change (22%). The template gains `story.md`.
  - Left out from `flai touches suggest`: `flai/internal/harness/adapters.go` (7%), which passes the prompt on unchanged; `flai/internal/serve/agents_test.go` (6%) and `agents.go`, which fill the `Request` the fields come from and need no change unless a field is missing; `docs/users/flai.md` and `design/system/flai-cli.md` (28% to 33%), whose `flai role` sections S-0999 changes when the commands cover the story role; the strategic and work-management conventions (14% to 16%), which S-1006 changes; and the guides, which S-1007 writes.
  - Callers left out on purpose (re-planned by planner-S-0998): `roles.Load` reads every file in `design/workflows/roles/`, and `roles.Baseline` feeds the dashboard's role list (`flai/internal/hostapi/hostapi.go` `ProjectRoles`), the guard's built-in tools (`flai/internal/guard/writes.go`), and `flai check`'s `roles.baseline` and `roles.definition` (`check_roles.go`). The story role must stay out of both lists, or `story.md` in the folder turns into a strategic role with a trigger, a generated `.claude/agents/story.md`, and a `roles.reserved` error. So T-4228 makes `Load` set the story role aside and T-4229 embeds it apart from `baselineNames`; the callers then need no change and are not touched. S-0999 brings the story role into `flai role list`, `show`, and `definition`.
  - `Begun.Said` stays in `harness.go`: `flai/internal/serve/agents_activity.go` and `agents_start.go` call it for the serve journal, so it is not prompt text this story removes.
- `after`: S-0997. This story writes the file in the format S-0997's ADR fixes: its fields, its situations, and the template fields.
- Five open stories name this one in `after` (S-0999, S-1001, S-1003, S-1004, S-1006), and `flai check` warns `wip.after-hub`. Each adds to the file and parser this story writes, so each `after` stands.
- Tasks: T-4227 (the golden test) and T-4228 (the parser) together, sharing no path; then T-4229 (the baseline file, which the parser must pass); then T-4230 (the render, against the golden test and the baseline); then T-4231 (the design).
- Forecast 1h30m, over the 49m `flai forecast` gives for size 25 (117 s per unit over 184 done feature stories in the large band). The story agent's prompt is about 550 lines of `harness.go` across some 20 branches; turning it into templates that render byte for byte takes several rounds against the golden test, which the size does not show, and keeping the story role out of the strategic roles' lists adds tests the size does not count. The delivery is the one `flai forecast` played out on 2026-12-17 (05:19), moved by the 41m added; flai's replan writes it again.
- Cost of delay: no value yet. `flai cod S-0998` finds no inputs on the story or on E-0040; TH-1527 asks the operator for them on the epic, and the plan's thread on this story asks again. Once they are set, this story's value is its share of E-0040's by forecast.
