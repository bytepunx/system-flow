---
id: T-3986
type: task
nature: feature
title: Add, clone, enable, disable, and remove a project's harness with flai serve agent harness
status: done
parent: S-0943
owner: alex
created: 2026-12-11T19:11:55Z
updated: 2026-12-11T20:56:14Z
transitions:
  - to: ready
    at: 2026-12-11T20:38:05Z
    by: agent-S-0943
  - to: in-progress
    at: 2026-12-11T20:38:06Z
    by: agent-S-0943
  - to: done
    at: 2026-12-11T20:56:14Z
    by: agent-S-0943
stream: S-0943
tags: [cli]
touches: [flai/cmd/serve_harness.go, flai/cmd/serve_agent.go, flai/cmd/serve_actions_test.go, docs/users/flai-reference.md, docs/operators/settings.md]
after: [T-3985]
usage:
  source: log
  seconds: 1088
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 93
      output: 41509
      cache_read: 5698684
      cache_write: 264343
      cost: 3.5245
---
# T-3986 Add, clone, enable, disable, and remove a project's harness with flai serve agent harness

## Work

Give `flai serve agent harness` (`flai/cmd/serve_harness.go`) the subcommands `add <name> --type <type>`, `clone <name> <new>`, `enable <name>`, `disable <name>`, and `remove <name>`, each for the project it runs in, with `--json`, calling the writers of T-3985; keep the existing setting flags working on a named harness; and make `flai serve agent` (`serve_agent.go`) show the project's harnesses by name with type and enabled. Waits for T-3985, whose writers it calls.

## Done when

`serve_actions_test.go` covers each subcommand and each refusal on a scratch host configuration, and `flai test` passes on `flai/cmd`.

## Notes
