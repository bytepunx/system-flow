---
id: S-0868
type: story
nature: improvement
title: "Remove \"removals from main\""
status: done
owner: alex
created: 2026-12-03T22:40:17Z
updated: 2026-12-03T23:28:10Z
transitions:
  - to: ready
    at: 2026-12-03T22:40:18Z
    by: alex
  - to: in-progress
    at: 2026-12-03T22:40:24Z
    by: agent-S-0868
  - to: review
    at: 2026-12-03T23:26:42Z
    by: agent-S-0868
  - to: done
    at: 2026-12-03T23:28:10Z
    by: orchestrator
tags: [dashboard, cli]
touches: [flaiover/src, flai/cmd, flai/internal/guard/guard_rules.go, flai/internal/hostapi/accept_keep_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/reads_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/writes_streams.go, flai/internal/hostapi/writes_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/mcpserver/accept.go, flai/internal/mcpserver/accept_test.go, flai/internal/mcpserver/queue.go, flai/internal/mcpserver/queue_test.go, flai/internal/mcpserver/resolve.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/preview/keep.go, flai/internal/preview/orchestrator.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/workitem/boardview.go, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/adrs/0155-a-rebased-story-branch-that-undoes-main-s-change-to-a-path-is-recorded-at-sync.md, design/adrs/0297-a-markdown-line-of-main-s-that-a-rebased-branch-removes-is-not-undone-when-a.md, design/adrs/0309-a-line-main-added-is-undone-only-when-the-rebased-branch-removes-it-at-the-line.md, design/adrs/0322-with-keep-removals-on-the-orchestrator-keeps-a-recorded-removal-of-main-s-lines.md, design/adrs/0337-a-one-line-yaml-or-json-flow-list-of-main-s-that-a-rebased-branch-removes-is.md, design/adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md, design/adrs/README.md, design/conventions/git.md, design/conventions/strategic-agents.md, design/system/continuous-improvement.md, design/system/flai-cli.md, design/system/project-manifest.md, design/system/server-performance.md, design/system/strategic-agents.md, design/system/workflow.md, design/workflows/roles/orchestrator.md, docs/operators/index.md, docs/users/flai.md, flai/internal/roles/baseline/orchestrator.md, template/CHANGELOG.md, template/root/design/conventions/git.md, template/root/design/conventions/strategic-agents.md, template/root/design/workflows/roles/orchestrator.md, flai/internal/roles/conditions.go, flai/internal/storygit/fix.go, flai/internal/storygit/mdmerge_test.go, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/internal/storygit/undone.go, flai/internal/storygit/undone_test.go, flai/internal/taskdone/taskdone_test.go, docs/operators/settings.md, docs/users/flai-reference.md, system-flow.yaml]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2788
  priced_by: harness
  turns:
    - day: 2026-12-03
      ceremony: 1
      work: 46
  models:
    - model: claude-opus-5-5
      input: 784
      output: 203259
      cache_read: 57621020
      cache_write: 1589756
      cost: 24.4546
  strategic:
    - kind: orchestrator
      seconds: 113
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 34
          output: 284
          cache_read: 1103871
          cache_write: 163062
          cost: 0.4139
        - model: claude-sonnet-5-5
          input: 10
          output: 78
          cache_read: 117726
          cache_write: 38254
          cost: 0.1292
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: alex
    at: 2026-12-03T22:40:17Z
---
# S-0868 Remove "removals from main"

## Goal

The removals from main often confuses changes to a document (they're usually expansions of existing lines) as "removing changes from main". Remove this behavior as it's only providing false positives.

## Acceptance criteria
- [x] Remove this check
- [x] Accept changes to contents in main when the branch is later
- [x] Rebase on main

## Tasks
- T-3702 Stop every consumer of the undone record: acceptance, keep-removal, the merge queue, MCP, the manifest permission, the guard, and the host API
- T-3703 Remove the undone check from the rebase, flai stream sync, and flai stream restore
- T-3704 Remove removals from main from the dashboard: the card's mark, the review's keep controls, and the restore route
- T-3705 Record the removal in an ADR, the living design, the conventions, the orchestrator's role, the docs, and the changelog
- T-3706 Regenerate the command reference and settings index, and drop keep_removals from this project's manifest

## Notes

### Accepted by the orchestrator

- Verified: a203264fbc87ebae6b4aebedcf7433b372c4be07
- At: 2026-12-03T23:28:10Z

Verdict: pass at a203264fbc87ebae6b4aebedcf7433b372c4be07
- 1: flai/internal/storygit/sync.go, flai/cmd/branch.go, flai/cmd/queue.go, flai/internal/preview/accept.go, flai/internal/mergequeue/eligible.go, flai/internal/mcpserver/accept.go, flai/internal/manifest/manifest_roles.go, flaiover/src/lib/components/Review.svelte, design/adrs/0339-flai-no-longer-records-warns-of-or-blocks-on-a-rebased-story-branch-s-removal.md
- 2: flai/internal/storygit/sync.go, flai/cmd/stream_sync.go, flai/internal/preview/accept.go, flai/cmd/accept_undone_test.go, flai/internal/storygit/sync_test.go
- 3: flai/cmd/stream_sync.go, flai/internal/storygit/sync.go
