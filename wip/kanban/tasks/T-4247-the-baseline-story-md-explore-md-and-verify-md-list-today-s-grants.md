---
id: T-4247
type: task
nature: feature
title: The baseline story.md, explore.md, and verify.md list today's grants
status: backlog
parent: S-1002
owner: alex
created: 2026-12-17T21:13:05Z
updated: 2026-12-31T23:03:38Z
transitions: []
stream: S-1002
tags: [cli, template]
touches: [flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/story.md, flai/internal/roles/baseline/explore.md, flai/internal/roles/baseline/verify.md, template/root/design/workflows/roles/story.md, template/root/design/workflows/roles/explore.md, template/root/design/workflows/roles/verify.md, design/workflows/roles/story.md, design/workflows/roles/explore.md, design/workflows/roles/verify.md, flai/cmd/role_test.go]
after: [T-4246]
---
# T-4247 The baseline story.md, explore.md, and verify.md list today's grants

## Work

Write into each baseline file the `tools`, `commands`, and `files` that today's Go allows the story's agent, the explorer, and the verifier: the read tables in `flai/internal/guard/guard_tables.go`, `subAgent` in `guard_rules.go`, ADR-0127's ADR writes, and ADR-0186's `flai components`. Keep the three copies of each equal. Waits for T-4246, whose validation the files must pass.

## Done when

- The copies are equal, the baseline test passes, and `flai check --strict` reports nothing on them.

## Notes
- Planner (planner-S-1002, 2026-12-29, revised 2026-12-31):
  - The reads every agent has, `MCPReads` and `cliReads` in `guard_tables.go`, stay in Go: the strategic roles and `flai check` (`RolesVocabulary`) use them too. The files list what a role has beyond them.
  - `subAgent` is in `flai/internal/guard/guard.go`, not in `guard_rules.go` as the Work says.
  - `story.md` lists `adr_new`. The HTTP MCP server cannot tell a sub-agent's call from its session's, so it judges both by the session's file (ADR-0413 §5), and a story's agent's sub-agents must keep `adr_new` there.
  - `TestShippedRolesNameFlaisToolsAndCommands` in `flai/cmd/role_test.go` holds the shipped role files to flai's own tools and commands, through `roles.Load`. S-0998 and S-1001 set these three files aside from `Load`, so extend the test to them. Otherwise a renamed command in `story.md` fails nothing.
