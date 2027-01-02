---
id: S-0998
type: story
nature: feature
title: Every prompt the story's agent gets is rendered from a baseline story role file, byte for byte as today
status: in-progress
parent: E-0040
owner: alex
created: 2026-12-17T21:07:50Z
updated: 2027-01-02T12:58:20Z
transitions:
  - to: ready
    at: 2027-01-02T12:40:39Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T12:58:20Z
    by: agent-S-0998
tags: [cli, template]
topics: [cli, template, go, harness]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/harness/prompt_golden_test.go, flai/internal/harness/testdata, flai/internal/harness/container.go, flai/internal/harness/container_test.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/roles/baseline.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/story.md, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/role_test.go, flai/internal/serve/container_test.go, flai/internal/pilot/run_test.go, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/workflow-agents.md, design/system/strategic-agents.md, design/system/flai-cli.md, template/CHANGELOG.md, flai/internal/workitem/front-matter-fields.txt]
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
      seconds: 1354
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 120
          output: 34377
          cache_read: 6395506
          cache_write: 242695
          cost: 3.9087
        - model: claude-opus-5-6
          input: 54
          output: 29904
          cache_read: 5636847
          cache_write: 280010
          cost: 3.9657
    - kind: orchestrator
      seconds: 248
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 54
          output: 391
          cache_read: 1686358
          cache_write: 328974
          cost: 0.7395
        - model: claude-opus-5-6
          input: 24
          output: 174
          cache_read: 945286
          cache_write: 195796
          cost: 1.429
        - model: claude-sonnet-5-5
          input: 1
          output: 4
          cache_read: 4272
          cache_write: 3454
          cost: 0.0065
cost_of_delay:
  value: 191.18
  by: planner-E-0040
  at: 2027-01-02T09:11:49Z
forecast:
  duration: 2h10m
  delivery: 2027-01-02T15:24:00Z
  basis: "Its own forecast of 2h10m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2027-01-02T12:58:16Z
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
- T-4651 flai serve hands the project's story.md to its story's agent's start, on the host and in a container

## Notes

- The situations are the branches of `Prompt` in `flai/internal/harness/harness.go` and its `why` switch; the fields come from `Request` in the same file. `roles.StartFields` and `Role.RenderStart` in `flai/internal/roles/start.go` render a strategic role's `start` and are the model.
- `roles.ReservedRoles` refuses `role: story` today (`flai/internal/roles/roles.go`). This story lets the built-in file use it, as the ADR says.
- The container's inner run loads role files from the mounted checkout (`flai/internal/pilot/run.go`); the prompt the outer run passes in is already rendered, so the pilot needs no change unless the ADR says otherwise.

### Planning

- Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new, one touch is added, and the forecast goes up to 2h10m. The six tasks, their four layers, and the `after` stand.
  - `flai/internal/workitem/front-matter-fields.txt`: design (ADR-0427), added for T-4228. The delegate confirmed on TH-1536 that an older flai passes over a name it does not know in `story.md`, and that the field names join this list. T-4228 and T-4230 have both in their Notes, and S-0997 decides it in the ADR.
  - T-4227 lists the cases `Prompt` gained since 2026-12-29: a send back with no thread, a decision of the delegate, an act that is done, and a stopped rebase in a container.
  - T-4651 reads the copy of `story.md` on the main branch, with git, as confirmed on TH-1534.
- Revisited on 2026-12-29 by planner-S-0998, against main at `ba366f8ac`, after planner-E-0040's pass of the same day. The five tasks and the `after` stand. This pass adds T-4651, nine touches, and the topic `harness`. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
- Found on this pass: no task put a project's own `story.md` in front of `Prompt`, so criterion 4 would have held in a test and not in a real start. T-4651 does it.
  - On the host, `builtinFile` in `flai/internal/serve/agents_start.go` gives a role file to the strategic roles alone and nothing to a story's agent.
  - In a container, the note above on the container's inner run is wrong. The start request carries fields, not a prompt. pilot calls the inner adapter's `Start`, which renders the prompt inside the container. A story's container mounts no `design/` of the main checkout, so the start request must carry the file.
  - Which copy is read, the main checkout's or the worktree's, is S-0997's ADR's to decide. T-4651 assumes the main checkout's, which T-4224 recommends.
- Touches, all files but one folder:
  - `flai/internal/harness/harness.go`, `harness_test.go`: layout. `Prompt` and its helpers, and its prompt tests.
  - `flai/internal/harness/prompt_golden_test.go` and `flai/internal/harness/testdata/`: layout. The test of criterion 1 and its recorded prompts. The folder is kept as a folder touch: the test writes one file per situation, whose names the task cannot know before it lists the situations, and the folder does not exist yet. No other open story touches it but S-1006, which records the prompts again after this story.
  - `flai/internal/roles/roles.go`, `roles_test.go`, `story.go`, `story_test.go`, `baseline.go`, `baseline_test.go`, `baseline/story.md`: layout. The story role's parse, its check, and its embedded baseline beside the six strategic ones.
  - `flai/internal/check/check_roles.go`: layout. Where `roles.file` is reported. `flai/internal/check/roles_test.go`: layout, added on this pass. Criterion 2 is about what `flai check` reports, and its test belongs there.
  - `flai/internal/serve/agents_start.go`, `role_test.go`, `container_test.go`, `flai/internal/harness/container.go`, `container_test.go`, `flai/internal/pilot/run_test.go`: layout, added on this pass for T-4651. The project's file reaches the start on the host and in a container.
  - `design/system/flai-cli.md`: design, added on this pass, and co-change (26%). Its table of the start request's fields gains the new one.
  - `template/root/design/workflows/roles/story.md`, `design/workflows/roles/story.md`: design (criterion 3).
  - `design/workflows/roles/README.md` and its template copy, `design/system/workflow-agents.md`: design (criterion 7). This story writes the README's `## The story role` section; each later story of E-0040 writes its own section.
  - `template/CHANGELOG.md`: co-change. The template gains `story.md`.
  - `design/system/strategic-agents.md`: co-change (14%), added on this pass. It names `instance` and `answeredStep`, which T-4230 removes; T-4231 changes it.
  - Left out from `flai touches suggest`: `flai/internal/harness/adapters.go` (7%), which passes the prompt on unchanged; `flai/internal/serve/agents.go` and `agents_test.go` (5%), since the start is built in `agents_start.go`; `docs/users/flai.md` (31%), whose `flai role` sections S-0999 changes when the commands cover the story role; the strategic and work-management conventions (14% to 16%), which S-1006 changes; `template/template.yaml` (11%), which names no role file; and the guides, which S-1007 writes. `--refs` on the functions T-4230 removes lists no code outside the harness that calls one, and the two design files above that name some.
  - Left out: `flai/internal/pilot/run.go`, which needs no change while the start request carries the file. It changes only if the ADR chooses the worktree's copy.
  - Callers left out on purpose: `roles.Load` reads every file in `design/workflows/roles/`, and its callers in `flai/internal/serve`, `flai/internal/hostapi`, `flai/internal/context/strategic.go`, and `check_roles.go` treat each as a strategic role. `roles.Baseline`, now six roles with `assistant` and `merger`, feeds the dashboard's role list (`hostapi.ProjectRoles`), the guard's built-in tools (`flai/internal/guard/writes.go`), `flai role`, and `flai check`'s `roles.baseline` and `roles.definition`. The story role must stay out of both lists, or `story.md` in the folder turns into a strategic role with a trigger, a generated `.claude/agents/story.md`, and a `roles.reserved` error. So T-4228 makes `Load` set the story role aside and T-4229 embeds it apart from `baselineNames`; the callers then need no change and are not touched. S-0999 brings the story role into `flai role list`, `show`, and `definition`.
  - `Begun.Said` stays in `harness.go`: `flai/internal/serve/agents_activity.go` and `agents_start.go` call it for the serve journal, so it is not prompt text this story removes.
- Situations beyond criterion 1's words, which its "every situation" covers: the send back's variants `Queue`, `Acceptance`, `Kluster`, and `State` (ADR-0312 §4), and its cases `RepliedIn`, `Replied`, and `Stays`; and `review`'s three texts (ADR-0405), which T-4230 takes out of the Go though criterion 4's list predates it. T-4227 records each. `Prompt` also answers `probe`, an agent image trial, and the assistant's turn, and routes the strategic roles and the merger to `startPrompt`. None is the story's agent's prompt, so they stay as they are.
- S-1067, in progress, claims `harness.go` too. T-4227 records the prompts as they stand on main when this story starts, so what S-1067 changes there is in them if it lands first. If it lands later, the sync brings its change to text this story has moved to `story.md`: move the change there and record that prompt again.
- `after`: S-0997. This story writes the file in the format S-0997's ADR fixes: its fields, its situations, and the template fields.
- Five open stories name this one in `after` (S-0999, S-1001, S-1003, S-1004, S-1006), and `flai check` warns `wip.after-hub`. Each adds to the file and parser this story writes, so each `after` stands.
- Tasks, in four layers: T-4227 (the golden test) and T-4228 (the parser) together, sharing no path; then T-4229 (the baseline file, which the parser must pass); then T-4230 (the render, against the golden test and the baseline); then T-4231 (the design) and T-4651 (the project's file at the start) together, sharing no path.
- Forecast 2h10m, over the 1h9m `flai forecast` gives for size 35 (118 s per unit over 197 done feature stories in the large band). Two done stories did the same for the strategic roles, moving prompts from Go into role files: S-0419 took 1h38m of agent time and S-0554 1h17m. This one has some 30 prompts to match byte for byte, and T-4651's start in a container, for which S-0705 did the like for a defined role in 50m with its own request field and refusals. It was 2h on 2026-12-29. The 10m added are for the new prompt cases and the unknown names of TH-1536.
- Delivery 2027-01-02T15:31Z is flai's playout plus the time added. It counts no wait for the operator, whose answers S-0997 needs first.
- Cost of delay 191.18 USD a week: its 2h10m of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527).
