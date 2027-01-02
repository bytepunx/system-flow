---
id: S-1004
type: story
nature: feature
title: task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:09:39Z
updated: 2027-01-02T12:36:52Z
transitions: []
tags: [cli, template]
topics: [cli, template, go]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/roles_test.go, flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/task_done.go, flai/cmd/task_done_test.go, flai/internal/mcpserver/task.go, docs/users/flai-reference.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/flai-cli.md, docs/users/flai.md, template/CHANGELOG.md, flai/internal/mcpserver/task_test.go, flai/internal/buildinfo/task-done-rules.txt, flai/internal/workitem/front-matter-fields.txt]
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
      seconds: 1538
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 46
          output: 38154
          cache_read: 2343138
          cache_write: 165818
          cost: 0.2382
        - model: claude-opus-5-5
          input: 116
          output: 27686
          cache_read: 4307091
          cache_write: 139868
          cost: 2.5345
        - model: claude-opus-5-6
          input: 78
          output: 50870
          cache_read: 6413957
          cache_write: 425887
          cost: 5.7076
    - kind: orchestrator
      seconds: 299
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 55
          output: 384
          cache_read: 1965128
          cache_write: 315039
          cost: 0.8339
        - model: claude-opus-5-6
          input: 42
          output: 270
          cache_read: 1639358
          cache_write: 366497
          cost: 2.5553
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
cost_of_delay:
  value: 102.94
  by: planner-E-0040
  at: 2027-01-02T09:12:56Z
forecast:
  duration: 1h10m
  delivery: 2027-01-03T02:21:00Z
  basis: "Its own forecast of 1h10m; 17th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002 and S-1003."
  by: flai
  at: 2027-01-02T12:36:52Z
finalized:
  by: alex
  at: 2026-12-23T00:39:51Z
---
# S-1004 task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline

## Goal

The task loop is data. The steps `task_done` runs (commit, sync, move, log, widen touches, check, inbox) and the hand-off before review are named in the story role's front matter, from a vocabulary flai implements, in an order `flai check` validates. The steps the ADR keeps fixed stay fixed; the others a project may leave out or reorder. The baseline is today's loop.

## Acceptance criteria

- [ ] `flai/internal/roles` validates the story role's loop: each step is in the vocabulary, the fixed steps are present and in their order, and `flai check` reports `roles.file` otherwise
- [ ] The baseline `story.md` names today's steps in today's order (commit, tell, sync, move, log, touches, check, inbox) and today's hand-off before review
- [ ] `flai task done` and the MCP tool `task_done` run the steps the story's role names, in its order, and a test shows the baseline gives today's result step for step
- [ ] A test with a project's `story.md` that leaves out `check` shows `task_done` skips it and says so in its answer
- [ ] The hand-off before review is rendered into the prompt from the role's front matter, as the ADR names it
- [ ] `design/workflows/roles/README.md` has a section `## The task loop`, and `design/system/flai-cli.md` and `docs/users/flai.md` say `flai task done`'s steps come from the story role

## Tasks
- T-4254 The roles package validates the story role's task loop and hand-off before review
- T-4255 The baseline story.md names today's task loop and hand-off before review
- T-4256 flai task done and task_done run the steps the story's role names, in its order
- T-4257 The story agent's prompt renders the hand-off before review from the role's front matter
- T-4258 The roles README, flai-cli.md, and the user guide say flai task done's steps come from the story role

## Notes

- `taskdone.Run` in `flai/internal/taskdone/taskdone.go` runs the steps in a fixed order (commit, tell, sync, move, log, touches, check, inbox); the step names are listed there. The MCP handler is `taskDone` in `flai/internal/mcpserver/task.go`, whose instruction text names the steps; the CLI is `flai/cmd/task_done.go`.
- On the epic's recommended choice 5, commit, sync, move, and widen touches stay fixed, since holds, overlaps, and the board rely on them; log, check, and inbox may be left out or reordered. The ADR settles it.

### Planning

Revisited on 2027-01-02 by planner-E-0040, against main at `f26ff7b8f`, once the epic had its cost of delay input (TH-1527). The value is new, and one touch is added: `flai/internal/workitem/front-matter-fields.txt`, from design (ADR-0427), for the fields T-4254 adds. The five tasks, their layers, the forecast, and the `after` stand.

Revisited on 2027-01-01 by planner-S-1004, its fourth pass, after flai serve confirmed the orchestrator's recommendation on TH-1536. The five tasks, their layers, the touches, and the `after` stand. This pass writes the confirmed answers in T-4224's Notes, for S-0997's ADR, and adds notes to T-4254, T-4256, and T-4257. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.

- Confirmed on TH-1536 as what S-0997's ADR recommends. The operator still settles the ADR.
  - `tell` is a fixed step, after `commit` and before `sync`. Criterion 2 names it as a step, and E-0040's choice 5 puts it in neither list.
  - A close reads the main branch's `story.md`, with git. So a story that changes the loop closes its own tasks by the old loop until it lands.
  - The ADR refines ADR-0107 too, which fixes the order of the steps.
- Assumed, and for the ADR to settle: the close-out, the review of the diff (ADR-0405, ADR-0416), and the evidence at the branch's head (ADR-0404) stay fixed in the hand-off, since the move to review relies on them. T-4224's Work recommends it.
- Confirmed on TH-1536 on 2027-01-02, by the delegate: an older flai passes over a name in `story.md` that it does not know, with a warning, and still starts the agent. S-0998 builds it (T-4228, T-4230), and T-4224 has it for the ADR. No task here waits for it.
- What landed since the last pass and bears on this story:
  - ADR-0416 (S-1090): the review of the diff runs while the close-out runs, so the steps of the hand-off overlap. T-4254's and T-4257's Notes say what follows.
  - ADR-0411 (S-1085): no close-out runs the tests that need real git, as most tests of a close do. T-4256's Notes say to run them by hand.
- Touches, all files, no folder:
  - `flai/internal/roles/story.go`, `story_test.go`: layout. The loop's vocabulary, its order check, and the template fields for the loop and the hand-off. S-0998 creates both files.
  - `flai/internal/check/roles_test.go`: layout. Criterion 1 says `flai check` reports `roles.file`; S-0998's `check_roles.go` already reports the roles package's errors, so only its test changes.
  - `flai/internal/roles/baseline/story.md` and its template and repository copies: design (criterion 2), and layout for criterion 5, since after S-0998 the hand-off's text lives in the file's templates.
  - `flai/internal/taskdone/taskdone.go`, `taskdone_test.go`, `flai/cmd/task_done.go`, `task_done_test.go`, `flai/internal/mcpserver/task.go`, `task_test.go`: layout (criteria 3 and 4). `taskDoneInstructions` in `task.go` says "all seven in that order".
  - `flai/internal/buildinfo/task-done-rules.txt`: design. ADR-0180 §1 raises the number in any change to what task done does, so that an older flai does not close tasks by today's loop in a project that changed its own.
  - `docs/users/flai-reference.md`: co-change. It is generated from `task_done.go`'s Short and Long, and `TestReferenceIsCurrent` fails until `make flai-reference` writes it again.
  - `flai/internal/harness/harness.go`, `harness_test.go`: layout (criterion 5). Today the hand-off is in `rules`, `delegation`, and `review`, and `closeTasks` lists the steps, each with its variants. S-0998 moves their text into `story.md` and leaves the fields here.
  - `design/workflows/roles/README.md` and its template copy, `design/system/flai-cli.md`, `docs/users/flai.md`: design and docs (criterion 6).
  - `template/CHANGELOG.md`: co-change. The template's `story.md` changes.
  - Left out from `flai touches suggest`: the operator guides `settings.md` and `index.md` (17% to 18%), since no setting or flag changes and the guide on the rules number stays true; the dashboard's documents (11%), since no page shows the steps; `workflow.md`, `strategic-agents.md`, and the work-management convention (6% to 13%), and beside them `design/conventions/git.md`, which describe the baseline and stay true (S-1006 and S-1007 own them); `project-manifest.md` (8%), since the manifest gains no key; `design/adrs/README.md` (9%), since the ADR is S-0997's; `mcpserver/server.go` and `folder.go` (3% to 4%), which carry `taskDoneInstructions` unchanged.
  - Left out from the code search: `flai/internal/hostapi/writes_items.go`, whose `task.done` runs `flai task done --json` and passes its answer on; `flai/internal/mcpserver/installed.go`, which passes on the installed flai's answer; ADR-0107 and ADR-0142, accepted.
- `after`: S-0998. This story adds the loop to the story role file and parser S-0998 writes (`flai/internal/roles/story.go`, `baseline/story.md`), and renders the hand-off through the templates and fields S-0998 moves out of `harness.go`. S-0998 waits for S-0997, whose ADR fixes the loop's vocabulary and which steps are fixed.
- Tasks: T-4254 (the vocabulary), then T-4255 (the baseline loop), then T-4256 (`task_done`) and T-4257 (the prompt) together, then T-4258 (the documents). T-4256 and T-4257 share no path, but T-4256's packages build on those T-4257 changes, so T-4257 takes a task worktree (D-0470).
- Forecast 1h10m, kept, over the 56m `flai forecast` gives for size 28 (118 s per unit over 197 done feature stories in the large band). The 14m over it are for the hand-off's host, container, verifier-off, and formula variants, which must render byte for byte. S-0269, which built `task_done`, took 1h09m of agent time.
- Delivery 2027-01-02T21:20Z is the playout of flai plus those 14m. It counts no wait for the operator, whose answers S-0997 needs first.
- Cost of delay 102.94 USD a week: its 1h10m of the 17h forecast over the eleven open stories, of the 1500 USD a week E-0040 costs (`time_lost_per_cycle: 10h`, decided on TH-1527).
