---
id: S-1027
type: story
nature: improvement
title: Use the merger agent when rebasing runs into conflicts
status: done
owner: alex
created: 2026-12-22T12:35:08Z
updated: 2026-12-22T17:47:06Z
transitions:
  - to: ready
    at: 2026-12-22T12:35:10Z
    by: alex
  - to: in-progress
    at: 2026-12-22T12:35:21Z
    by: agent-S-1027
  - to: review
    at: 2026-12-22T17:16:45Z
    by: agent-S-1027
  - to: validate
    at: 2026-12-22T17:33:04Z
    by: flai
  - to: done
    at: 2026-12-22T17:47:06Z
    by: orchestrator
tags: [cli]
topics: [workflow, template, acceptance]
touches: [flai/cmd, flai/internal/workflow/rules.go, flai/internal/workflow/rules_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/internal/mcpserver/server.go, flai/internal/workflow/baseline/board.md, template/root/design/workflows/board.md, design/system/workflow.md, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/storygit/sync.go, flai/internal/taskdone/taskdone.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/upgrade/rebase.go, flai/internal/upgrade/rebase_test.go, flai/internal/upgrade/session.go, flai/internal/upgrade/blocks.go, flai/internal/upgrade/resolve.go, flai/internal/upgrade/approve.go, flai/internal/roles/roles.go, flai/internal/roles/baseline/merger.md, design/workflows/roles/merger.md, template/root/design/workflows/roles/merger.md, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/hostapi/upgrade.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/writes_actions.go, scripts/close-out.sh, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/template.md, design/adrs/README.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/index.md, docs/operators/runbooks/change-the-board.md, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/workflow/baseline_test.go, design/issues/I-0518-an-older-flai-refuses-to-open-a-project-whose-board-names-a-rule-a-newer-flai.md, design/issues/summary.md, design/adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md, docs/operators/settings.md, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, flai/internal/mcpserver/task.go, flai/internal/serve/verifyjob.go, flai/internal/storygit/merger.go, flai/internal/storygit/merger_test.go, flai/internal/taskdone/merger_test.go, flai/internal/upgrade/syncmerger.go, flai/internal/upgrade/syncmerger_test.go, flai/internal/verify/rebased_merge_test.go, template/root/scripts/close-out.sh, flai/internal/guard/guard.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/agents.go, flai/internal/serve/role.go, flai/internal/serve/role_test.go, design/issues/I-0519-the-close-out-commits-edits-made-while-its-tiers-ran-and-records-its-pass-at.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 16904
  priced_by: harness
  turns:
    - day: 2026-12-22
      ceremony: 10
      hand_edits: 1
      work: 127
  subagents:
    - type: explorer
      runs: 1
      calls: 32
      cost: 0.2717
      last: 2026-12-22T12:36:35Z
    - type: general-purpose
      runs: 7
      calls: 554
      cost: 48.4373
      last: 2026-12-22T16:25:06Z
    - type: verifier
      runs: 1
      calls: 9
      cost: 0.3261
      last: 2026-12-22T16:47:32Z
  models:
    - model: claude-haiku-5-5
      input: 66
      output: 26633
      cache_read: 3643873
      cache_write: 166726
      cost: 0.2717
    - model: claude-opus-5-5
      input: 9261
      output: 588102
      cache_read: 123305956
      cache_write: 4377341
      cost: 60.6374
    - model: claude-sonnet-5-5
      input: 22
      output: 6079
      cache_read: 457531
      cache_write: 87825
      cost: 0.3261
  strategic:
    - kind: orchestrator
      seconds: 215
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 76
          output: 546
          cache_read: 2332698
          cache_write: 414061
          cost: 1.0213
        - model: claude-sonnet-5-5
          input: 6
          output: 42
          cache_read: 53792
          cache_write: 43568
          cost: 0.0823
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: alex
    at: 2026-12-22T12:35:08Z
  value: 150
  by: planner-S-1027
  at: 2026-12-22T12:43:23Z
forecast:
  duration: 4h
  delivery: 2026-12-22T17:00:00Z
  basis: "Adjusted from flai forecast's 4m (size 4 from 2 criteria and 2 folder touches) to the template upgrade stories it generalises: S-1017 1.6h and S-1018 1.8h of agent time, plus about 45m for criterion 1 (T-4356); TH-1567 moved the dashboard's merge page to a story of its own, so 4h stands."
  by: planner-S-1027
  at: 2026-12-22T12:53:47Z
---
# S-1027 Use the merger agent when rebasing runs into conflicts

## Goal

Stories should not move to review when the rebase fails due to merge conflicts.

Instead, if a rebase fails with conflicts, use the merger agent and UX to handle them before moving the story to review.

## Acceptance criteria
- [x] Stories do not land in the review lane if they did not rebase onto main successfully
- [x] Use the merger agent to resolve conflicts on rebase; the merge UX for it is S-1028, split out on TH-1567

## Tasks
- T-4356 Refuse the move to review while the story's branch has not rebased onto main
- T-4357 Record the story rebase merge in an ADR that refines ADR-0398 and ADR-0313
- T-4358 Record a story's stopped rebase as a merge session of blocks, decisions, and conversations under .flai-cache/merge
- T-4359 Let flai upgrade status, resolve, and block take a story's rebase merge, and add its host methods for the dashboard
- T-4360 Start the merger on a story's rebase merge, scoped to that story's worktree, behind its host action
- T-4361 Hand a rebase that stops on conflicts to the merger in all four places, and continue it once every file is approved
- T-4362 Bring the design and the docs up to the story rebase merge and the rebased rule

## Notes

### Planning

The plan follows TH-1567, which the operator confirmed on 2026-12-22. It uses option A, approval B, and all four places. The dashboard's merge page is split into a story of its own.

Touches, by where each came from:

- Declared by the operator, kept: `flaiover/src` and `flai/cmd`. Both are folders.
  - `flai/cmd` stays because T-4357's ADR may name commands of their own for a story's rebase merge, in files no task can name yet.
  - `flaiover/src` stays only because the operator declared it. Under TH-1567's split, the merge page and its touch belong to the new story, and no task here changes `flaiover/src`. The story's agent may drop the touch when it rewords criterion 2.
- Design and layout, criterion 1 (T-4356): the rule in `flai/internal/workflow/rules.go` and `flai/internal/workitem/rules.go`, and its callers in `flai/internal/workitem/transition.go` and `flai/internal/mcpserver/server.go`. Also the three boards, `design/system/workflow.md`, and `flai/internal/serve/lane_land.go`, each with its test.
- Design and layout, criterion 2:
  - The session model from S-1018 and ADR-0398 (T-4358): `flai/internal/upgrade/session.go`, `blocks.go`, `resolve.go`, `approve.go`, and a new `rebase.go`.
  - Its commands and host methods (T-4359): `flai upgrade` under `flai/cmd`, and `flai/internal/hostapi/upgrade.go`.
  - The merger's start and guard (T-4360): `flai/internal/serve/merger.go` and `serve.go`, `flai/internal/roles/roles.go`, the three copies of the merger's role file, `flai/internal/guard/roles.go`, and `flai/internal/hostapi/writes_actions.go`.
  - The four places a rebase stops on conflicts today (T-4361): `flai/internal/storygit/sync.go`, `flai/internal/taskdone/taskdone.go`, `flai/internal/serve/resolvejob.go`, `flai/internal/serve/statejob.go`, `flai accept` and `flai stream sync` under `flai/cmd`, and `scripts/close-out.sh`.
- Design (T-4357, T-4362):
  - `design/system/strategic-agents.md` § The merger (S-1018)
  - `design/system/flai-cli.md` § The close-out job
  - `design/system/template.md` § The upgrade session
  - `design/adrs/README.md`, for the new ADR that refines ADR-0398 and ADR-0313
- Co-change: `docs/users/flai.md`, `docs/users/flai-reference.md`, and `docs/operators/index.md`. They change with `flai/cmd` and with a host action.

Figures:

- Forecast 4h, adjusted from `flai forecast`'s 4m. That figure sizes the story at 4, from 2 criteria and 2 folder touches, which misses the work. S-1017's session took 1.6h of agent time, and S-1018's merger took 1.8h. This story generalises both to a story's rebase, and criterion 1 adds about 45m. TH-1567 moved the merge page out, so the 1h to 1.25h that S-1019 and S-1020 took is not counted.
- Delivery 2026-12-22T17:00Z: the story started at 12:36Z, and 4h of agent time puts it there.
- Cost of delay 150 USD a week, as `flai cod` works it out from the operator's 1h lost per 168h cycle at 150 USD an hour. The story is under way, so the value orders nothing now.
- No `after`: the story reads no other open story's output.

### Follow-ups for this repository once a release carries S-1027

The installed flai, 1.135.3, runs this repository's MCP server, guard, and `flai serve`. It does not know what this story adds, so two of this repository's own files stay as they were until the host runs a release with it:

- `design/workflows/board.md`: add `rebased` after `clean-worktree` on the move from in-progress to review, as the baseline and the template boards have it. The installed flai refuses to open a project whose board names a rule it does not know (I-0518). Until then, criterion 1 holds for every project on the baseline or template board, and here only through the close-out's sync step.
- `design/workflows/roles/merger.md`: add `.flai-cache/worktrees/` to `files`, as the baseline and template copies have it. The installed guard does not narrow that entry to one story's conflicting paths, so a template upgrade merger could edit any story's worktree.
- 2026-12-22T17:33:04Z: moved to validate: approved by orchestrator at 2026-12-22T17:32:31Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 707c8082dcfb7fb832a3f6910a2e0db3bfe1f73e
- Lane: S-1027-20261222T173305Z
- Enqueued verified: 707c8082dcfb7fb832a3f6910a2e0db3bfe1f73e
- At: 2026-12-22T17:47:06Z

Verdict: pass, close-out passed every step at 707c8082 and the diff meets both criteria
- 1: flai/internal/workflow/rules.go, flai/internal/workitem/rules.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/internal/mcpserver/server.go, flai/internal/serve/lane_land.go, flai/internal/verify/story.go, flai/internal/storygit/sync.go, scripts/close-out.sh, flai/internal/workflow/baseline/board.md, template/root/design/workflows/board.md, design/system/workflow.md
- 2: flai/internal/upgrade/rebase.go, flai/internal/upgrade/syncmerger.go, flai/internal/upgrade/blocks.go, flai/internal/upgrade/approve.go, flai/internal/upgrade/session.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_resolve.go, flai/cmd/upgrade_block.go, flai/internal/hostapi/upgrade.go, flai/internal/serve/merger.go, flai/internal/guard/roles.go, flai/internal/roles/baseline/merger.md, flai/internal/storygit/merger.go, flai/internal/taskdone/taskdone.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/cmd/accept_merger.go, flai/cmd/stream_sync.go, design/adrs/0400-a-story-s-rebase-that-stops-on-conflicts-flai-cannot-settle-becomes-a-rebase.md
