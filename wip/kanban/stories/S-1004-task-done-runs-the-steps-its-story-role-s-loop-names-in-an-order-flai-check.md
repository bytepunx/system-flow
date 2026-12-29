---
id: S-1004
type: story
nature: feature
title: task_done runs the steps its story role's loop names, in an order flai check validates, with today's as the baseline
status: backlog
parent: E-0040
owner: alex
created: 2026-12-17T21:09:39Z
updated: 2026-12-29T21:52:21Z
transitions: []
tags: [cli, template]
topics: [cli, template, go]
touches: [flai/internal/roles/story.go, flai/internal/roles/story_test.go, flai/internal/check/roles_test.go, flai/internal/roles/baseline/story.md, template/root/design/workflows/roles/story.md, design/workflows/roles/story.md, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/task_done.go, flai/cmd/task_done_test.go, flai/internal/mcpserver/task.go, docs/users/flai-reference.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, design/system/flai-cli.md, docs/users/flai.md, template/CHANGELOG.md]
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
      seconds: 897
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
    - kind: orchestrator
      seconds: 118
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 55
          output: 384
          cache_read: 1965128
          cache_write: 315039
          cost: 0.8339
        - model: claude-sonnet-5-5
          input: 0
          output: 4
          cache_read: 4271
          cache_write: 3453
          cost: 0.0065
forecast:
  duration: 1h10m
  delivery: 2026-12-30T08:22:00Z
  basis: "Its own forecast of 1h10m; 12th in the pull order with an in-progress limit of 4, behind S-1014, S-1067, S-1071, S-1078, S-0241, S-1073, S-1080, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002 and S-1003."
  by: flai
  at: 2026-12-29T21:52:21Z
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

- Revisited on 2026-12-29 by planner-E-0040, against main since 2026-12-23. The touches, `after`, and tasks stand. The operator finalized this story on 2026-12-23, so its goal and criteria are as they stood.
  - The hand-off before review now holds the verifier's review, in a function of its own, `review` (ADR-0405), and the evidence at the branch's head, in `rules` (ADR-0404). T-4257 renders each variant. S-0997's ADR is asked to keep both fixed, since the move to review relies on them.
  - `task_done`'s inbox step lists the answered threads too (ADR-0403), inside the step, so the vocabulary does not change. A project that leaves the inbox step out loses that nudge; the move to review still resolves them.

Re-planned by planner-S-1004 on 2026-12-17, over planner-E-0040's plan; revisited by planner-S-1004 on 2026-12-23.

- Touches, all files, no folder, unchanged on the revisit:
  - `flai/internal/roles/story.go`, `story_test.go`: layout. The loop's vocabulary, its order check, and the template fields for the loop and the hand-off. S-0998 creates both files.
  - `flai/internal/check/roles_test.go`: layout, added in the re-plan. Criterion 1 says `flai check` reports `roles.file`; S-0998's `check_roles.go` already reports the roles package's errors, so only its test changes, as in S-0999, S-1001, and S-1003.
  - `baseline/story.md` and its template and repository copies: design (criterion 2), and layout for criterion 5, since after S-0998 the hand-off's text lives in the file's templates.
  - `flai/internal/taskdone/taskdone.go`, `taskdone_test.go`, `flai/cmd/task_done.go`, `task_done_test.go`, `flai/internal/mcpserver/task.go`: layout. `Run` holds the steps as a slice literal over the step constants (lines 45 to 52 on 2026-12-23); `task_done.go`'s Long text numbers the steps; `task.go`'s `taskDoneInstructions` says "all seven in that order" and reaches the MCP instructions through `server.go` and `folder.go`, which need no change. No commit has changed these files since the re-plan.
  - `docs/users/flai-reference.md`: co-change, kept. It is generated from `task_done.go`'s Short and Long, and `TestReferenceIsCurrent` fails until `make flai-reference` writes it again.
  - `flai/internal/harness/harness.go`, `harness_test.go`: layout (criterion 5). Today the hand-off is in `rules` (the ready clause) and `delegation` (`preReview`), and `closeTasks` lists the steps, each in a host and a container variant; S-0998 moves their text into `story.md` and leaves the fields here. S-1027's and S-1018's merger commits changed `harness.go` since the re-plan but not these functions.
  - `design/workflows/roles/README.md` and its template copy, `design/system/flai-cli.md` (the `flai task done` row and the `taskdone/` tree comment), `docs/users/flai.md` (the numbered steps and the MCP table row): design and docs (criterion 6).
  - `template/CHANGELOG.md`: co-change. The template's `story.md` changes.
  - Left out from `flai touches suggest` on the revisit: the operator guides `settings.md` and `index.md` (17% to 19%), since no setting or flag changes; the dashboard's documents (10% to 11%); `workflow.md` and `strategic-agents.md` (9% to 11%), which S-1007's overview covers; `project-manifest.md` (8%), since the manifest gains no key; `mcpserver/server.go` and `folder.go` (4%), which carry `taskDoneInstructions` unchanged. Left out from the code search: `design/conventions/git.md` and `work-management.md` and their template copies, and `design/system/workflow.md`, which list the steps as the baseline runs them and stay true, since the baseline is today's loop (S-1006 owns the conventions' shared text); ADR-0107 and ADR-0142, accepted; comments in `hostapi/writes_items.go` and `buildinfo/buildinfo.go`, which describe the baseline.
- `after`: S-0998. This story adds the loop to the story role file and parser S-0998 writes (`flai/internal/roles/story.go`, `baseline/story.md`), and renders the hand-off through the templates and fields S-0998 moves out of `harness.go`. S-0998 waits for S-0997, whose ADR fixes the loop's vocabulary and which steps are fixed.
- Tasks: T-4254 (the vocabulary), then T-4255 (the baseline loop), then T-4256 (`task_done`) and T-4257 (the prompt) together, sharing no path, then T-4258 (the documents). The revisit found all five standing as the re-plan left them.
- Forecast 1h10m, over the 50m `flai forecast` gives for size 25 (118 s per unit over 197 done feature stories in the large band). It was 1h for the host and container variants that must render byte for byte, and the generated `flai-reference.md`. The 10m added are the hand-off's verifier-off and formula variants. flai's replan keeps the delivery.
- Cost of delay: no value yet. `flai cod S-1004` still finds no inputs on the story or on E-0040. TH-1527 has asked the operator for them on the epic since 2026-12-17, with `time_lost_per_cycle: 10h` recommended. Once they are set, this story's value is its share of E-0040's by forecast.
