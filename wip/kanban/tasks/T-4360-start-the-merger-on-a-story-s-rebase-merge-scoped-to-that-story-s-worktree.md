---
id: T-4360
type: task
nature: feature
title: Start the merger on a story's rebase merge, scoped to that story's worktree, behind its host action
status: done
parent: S-1027
owner: alex
created: 2026-12-22T12:52:58Z
updated: 2026-12-22T15:38:44Z
transitions:
  - to: ready
    at: 2026-12-22T15:38:39Z
    by: agent-S-1027
  - to: in-progress
    at: 2026-12-22T15:38:39Z
    by: agent-S-1027
  - to: done
    at: 2026-12-22T15:38:44Z
    by: agent-S-1027
stream: S-1027
tags: [cli]
touches: [flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/roles/roles.go, flai/internal/roles/baseline/merger.md, design/workflows/roles/merger.md, template/root/design/workflows/roles/merger.md, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/cmd/guard.go, flai/internal/hostapi/writes_actions.go, docs/operators/settings.md, flai/cmd/serve_agent.go, flai/internal/guard/guard.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/agents.go, flai/internal/serve/role.go, flai/internal/serve/role_test.go]
after: [T-4357, T-4359]
usage:
  source: log
  seconds: 5
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1566
      output: 99420
      cache_read: 20845068
      cache_write: 739996
      cost: 10.2508
---
# T-4360 Start the merger on a story's rebase merge, scoped to that story's worktree, behind its host action

## Work

S-1027 criterion 2: flai serve starts the merger for a story's rebase merge, as it starts it for a template upgrade session (`design/system/strategic-agents.md` § The merger (S-1018)).

- Add the host action T-4357's ADR names, such as `rebase-merge`, off by default, to `flai/internal/hostapi/writes_actions.go`. Give it consent text that says where the merger then edits. Map it to the merger in `roles.BuiltinActions` in `flai/internal/roles/roles.go`.
- Widen `mergerWatch` in `flai/internal/serve/merger.go` to the open rebase merges under `.flai-cache/merge/`. Start the merger once per round of each, and again for a block whose conversation awaits it, with the same once-per-message and one-run-per-project rules. `mergerCheck` refuses with the same reasons, reading the new action for a story's merge. The run's start prompt names the story, its worktree, and `--story S-nnnn` for the commands from T-4359.
- Extend the merger's role file in all three copies: `design/workflows/roles/merger.md`, `flai/internal/roles/baseline/merger.md`, and `template/root/design/workflows/roles/merger.md`. Add the second action, the story's worktree under `.flai-cache/worktrees/` among its `files`, and the start prompt's story case.
- Hold the merger, in `flai/internal/guard/roles.go` and `flai/cmd/guard.go`, to the conflicting paths of the story its run was started for. Refuse every other story's worktree, the story's other files, git writes, and `--restore` and `--approve`, as for an upgrade.
- Export a check the four places in T-4361 call to learn whether the merger can run for the project now. It is false with no flai serve, with the action off, or with the merger's agent disabled.

## Done when

- Serve tests show the merger started once for a story's rebase merge round and again for a block's new message.
- Serve tests show the merger not started while the action is off, and the check reporting why.
- Guard tests show the merger's edit passed on a conflicting path of its story and refused on another story's worktree and on a non-conflicting file.
- The three role files match, `flai check --strict` passes, and `flai test` on the changed paths passes.

## Notes
