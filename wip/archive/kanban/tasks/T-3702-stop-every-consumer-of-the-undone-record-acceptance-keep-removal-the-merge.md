---
id: T-3702
type: task
nature: improvement
title: "Stop every consumer of the undone record: acceptance, keep-removal, the merge queue, MCP, the manifest permission, the guard, and the host API"
status: done
parent: S-0868
owner: alex
created: 2026-12-03T22:42:41Z
updated: 2026-12-03T23:01:11Z
transitions:
  - to: ready
    at: 2026-12-03T22:43:08Z
    by: agent-S-0868
  - to: in-progress
    at: 2026-12-03T22:43:08Z
    by: agent-S-0868
  - to: done
    at: 2026-12-03T23:01:11Z
    by: agent-S-0868
stream: S-0868
tags: []
touches: [flai/cmd/accept.go, flai/cmd/accept_keep_orchestrator_test.go, flai/cmd/accept_undone_test.go, flai/cmd/accept_resolve.go, flai/cmd/branch.go, flai/cmd/move.go, flai/cmd/move_refused_test.go, flai/cmd/queue.go, flai/cmd/queue_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/preview/keep.go, flai/internal/preview/orchestrator.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/mcpserver/accept.go, flai/internal/mcpserver/accept_test.go, flai/internal/mcpserver/queue.go, flai/internal/mcpserver/queue_test.go, flai/internal/mcpserver/resolve.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/manifest_test.go, flai/internal/guard/guard_rules.go, flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/reads_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_items.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/writes_streams.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/accept_keep_test.go, flai/internal/workitem/boardview.go]
usage:
  source: log
  seconds: 1083
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 327
      output: 84726
      cache_read: 24018643
      cache_write: 662671
      cost: 10.1936
---
# T-3702 Stop every consumer of the undone record: acceptance, keep-removal, the merge queue, MCP, the manifest permission, the guard, and the host API

## Work

Remove what reads the record of paths a rebased branch "undoes" of main (ADR-0155, ADR-0322): `flai accept` no longer refuses or previews `undoes_main`, and `--keep-removal`/`--reason` go from `flai accept` and `flai queue add`, with `### Removals kept` in Notes; `flai accept --resolve` and `flai move` stop naming undone paths; the preview's `undoes_main`, `preview.HeldKeeps`/`KeptHeld` and keep.go go; the merge queue stops refusing an undoing branch (`undone_main` reason) and stops carrying keeps; the MCP tools `accept` and `queue_add` lose `keep_removals`; `orchestration.permissions.keep_removals` is retired: still read without an error, so existing manifests stay valid, granting nothing and listed nowhere; the guard rule naming it goes; the host API drops the board card's `undoes_main`, `item.accept`'s `keep_removals` (an older dashboard's field is ignored), and the `stream.restore` method. The storygit producer stays for T-next, so the tree builds between tasks. Tests that proved the check go; a test shows an acceptance of a rebased branch that removes lines main added lands with the branch's content. First layer, beside the dashboard and docs tasks, which touch no Go file.

## Done when

- No consumer of `storygit.Undone`/`RecordedUndone`/`UndoesMain` is left outside `flai/internal/storygit` and `flai/cmd/stream*.go`/`branch.go`; `flai test` on the changed paths passes but for the generated-reference tests T-last regenerates.

## Notes
