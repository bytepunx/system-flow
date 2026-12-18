---
id: T-4244
type: task
nature: feature
title: flai role definition --write writes the sub-agents' definitions, the template drops its static copies, and this repository's become links
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:50Z
updated: 2026-12-17T22:50:39Z
transitions: []
stream: S-1001
tags: [cli, template]
touches: [flai/cmd/role.go, flai/cmd/role_test.go, flai/internal/check/check_roles.go, flai/internal/check/roles_test.go, docs/users/flai-reference.md, template/root/.claude/agents/explorer.md, template/root/.claude/agents/verifier.md, ".claude/agents/explorer.md", ".claude/agents/verifier.md"]
after: [T-4243]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 2
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 13
          cache_read: 62781
          cache_write: 17925
          cost: 0.0294
---
# T-4244 flai role definition --write writes the sub-agents' definitions, the template drops its static copies, and this repository's become links

## Work

Make `flai role definition --write` write `explorer.md` and `verifier.md` to `.flai-cache/agents/` with the strategic roles' definitions, and print the `ln -sf` command for each `.claude/agents` file that is not the link. Make `agentCopies` in `check_roles.go` report `roles.definition` for a sub-agent's copy that is neither the link nor equal to the generated definition, and nothing for a missing file or a dangling link. Remove the two files from `template/root/.claude/agents/`. Ask the operator on a thread on S-1001 to make this repository's two links, as ADR-0236 has them make the strategic roles' links, since `.claude/` is protected. Waits for T-4243, whose generation it writes.

## Done when

- `role_test.go` covers the writes and the printed commands, and a check test covers each `roles.definition` case.
- The template ships no `.claude/agents/explorer.md` or `verifier.md`, and this repository's are the links.

## Notes
