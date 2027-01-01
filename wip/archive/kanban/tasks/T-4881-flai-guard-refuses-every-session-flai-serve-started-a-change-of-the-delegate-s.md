---
id: T-4881
type: task
nature: feature
title: flai guard refuses every session flai serve started a change of the delegate's classes, by command, by the host API, and by an edit of system-flow.yaml
status: done
parent: S-1135
owner: alex
created: 2027-01-01T01:54:38Z
updated: 2027-01-01T09:20:18Z
transitions:
  - to: ready
    at: 2027-01-01T08:50:05Z
    by: agent-S-1135
  - to: in-progress
    at: 2027-01-01T08:50:05Z
    by: agent-S-1135
  - to: done
    at: 2027-01-01T09:20:17Z
    by: agent-S-1135
stream: S-1135
tags: [cli]
touches: [flai/internal/guard/classes.go, flai/internal/guard/classes_test.go, flai/internal/guard/call.go, flai/internal/guard/guard.go, flai/internal/guard/claudecode.go, flai/internal/guard/claudecode_test.go, flai/internal/guard/opencode.go, flai/internal/guard/opencode_test.go, flai/cmd/guard.go, docs/users/flai-reference.md, flai/cmd/guard_classes_test.go]
after: [T-4879]
usage:
  source: log
  seconds: 1812
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 5562
      output: 48173
      cache_read: 3793956
      cache_write: 377393
      cost: 4.1725
---
# T-4881 flai guard refuses every session flai serve started a change of the delegate's classes, by command, by the host API, and by an edit of system-flow.yaml

## Work

Keep the classes the operator's, as ADR-0433 sections 4 and 7 say. It waits for T-4879, whose list and reading of the manifest it uses.

The strategic roles are refused `flai manifest set` already, since no role file grants it. A story's agent is not: today the guard lets it change any setting of the manifest. Add one rule for every session `flai serve` started and every sub-agent, whatever its role or permissions, on the pattern of `shared.go`. It refuses a change of any key under `roles.delegate.permissions`:

- **By command.** `flai manifest set` with such a key, set or with `--unset`, and with a key the shell would expand, since the guard cannot read which one it is.
- **Through the host API.** `flai hostapi settings.manifest` from a shell, whatever it carries. It is the dashboard's way in, and an agent has `flai manifest set` for the settings it may change.
- **By the harness's edit tools.** An edit, a patch, or a whole write of `system-flow.yaml`, in the main checkout or a story's worktree, after which a class would read otherwise than before. Every other edit of the file passes, so a story's agent still changes its tests or its sub-projects there. To judge an edit, the guard needs its old and new text, which neither harness's reader keeps today. When the file as it would be cannot be read as YAML, the edit is refused only if it touches the `roles` block.

The refusal says that the classes are the operator's, where they change one (the delegate's settings page, or `flai manifest set` in their own shell), and, for a session, to ask on a thread. The operator's own session and the dashboard are not held.

The guard reads a command line and not what a program then writes, so a script that rewrites `system-flow.yaml` passes it. Say so in the guard's own text, as it does for the bearer.

Say the rule in `flai guard`'s help and regenerate the reference. Drop `roles.go` from the touches if the rule needs nothing there.

## Done when

- Tests refuse each of the three ways for a story's agent, its sub-agent, the planner, the orchestrator, the analyzer, the curator, the merger, the assistant with every permission on, a role a project defines, and the delegate itself.
- Tests let the operator's own session make each change, and let a story's agent set another key and edit another part of `system-flow.yaml`.
- Failure cases are covered: a key quoted, expanded, or second on the line; `--unset`; an edit that removes the whole `roles` block; one that adds a class where none was; a file that does not exist yet; and a result that is not YAML.
- The refusal names the key and what to do instead, for both harnesses.
- `flai test` passes on the paths.

## Notes
