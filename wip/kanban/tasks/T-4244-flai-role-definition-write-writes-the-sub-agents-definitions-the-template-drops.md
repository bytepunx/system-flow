---
id: T-4244
type: task
nature: feature
title: flai role definition --write writes the sub-agents' definitions, the template drops its static copies, and this repository's become links
status: backlog
parent: S-1001
owner: alex
created: 2026-12-17T21:12:50Z
updated: 2026-12-29T21:18:51Z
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
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 33
          cache_read: 163556
          cache_write: 35369
          cost: 0.0735
---
# T-4244 flai role definition --write writes the sub-agents' definitions, the template drops its static copies, and this repository's become links

## Work

Make `flai role definition --write` write `explorer.md` and `verifier.md` to `.flai-cache/agents/` with the strategic roles' definitions, and print the `ln -sf` command for each `.claude/agents` file that is not the link. Make `agentCopies` in `check_roles.go` report `roles.definition` for a sub-agent's copy that is neither the link nor equal to the generated definition, and nothing for a missing file or a dangling link. Run `make flai-reference` once the command's help changes, since `reference_test.go` fails while `docs/users/flai-reference.md` is stale. Remove the two files from `template/root/.claude/agents/`. Ask the operator on a thread on S-1001 to make this repository's two links, as ADR-0236 has them make the strategic roles' links, since `.claude/` is protected. Waits for T-4243, whose generation it writes.

## Done when

- `role_test.go` covers the writes and the printed commands, and a check test covers each `roles.definition` case.
- `docs/users/flai-reference.md` matches the help of `flai role definition`.
- `role_test.go` covers a `.flai-cache/agents/` that cannot be written, which is an error that names it.
- The template ships no `.claude/agents/explorer.md` or `verifier.md`, and this repository's are the links.

## Notes

- Planner (planner-E-0040, 2026-12-29): removing the template's two copies is a write under `.claude/` too. The story's agent makes it, not a task sub-agent, and it waits for the operator's `allow` while `auto-approve` is off, as S-1069's writes to `verifier.md` did (TH-1687). `verifier.md` changed in S-1069: T-4242 takes the file as it stands when the story runs.
