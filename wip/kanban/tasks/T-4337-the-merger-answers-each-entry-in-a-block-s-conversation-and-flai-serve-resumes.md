---
id: T-4337
type: task
nature: feature
title: The merger answers each entry in a block's conversation, and flai serve resumes it on one
status: backlog
parent: S-1021
owner: alex
created: 2026-12-19T19:44:13Z
updated: 2026-12-20T04:59:12Z
transitions: []
stream: S-1021
tags: [cli, template, agents]
touches: [template/root/design/workflows/roles/merger.md, design/workflows/roles/merger.md, flai/internal/roles/baseline/merger.md, template/CHANGELOG.md, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go]
after: [T-4335]
---
# T-4337 The merger answers each entry in a block's conversation, and flai serve resumes it on one

## Work

Tell the merger in its role file how to answer a block's conversation: read the entry and the block's three versions, reply with `flai upgrade block --say`, and rewrite the block in the worktree when the operator asks for it, recording a new resolution. Keep the three copies alike byte for byte (D-0433) and add a line to `template/CHANGELOG.md` under `## Unreleased`. In `flai/internal/serve/merger.go`, start or resume the merger when an entry by the operator is added to a block's conversation, once per entry, behind the host action. Test that an operator's entry starts one run and the merger's own reply starts none. It waits for T-4335, whose conversation it answers.

## Done when

An operator's entry on a block starts the merger once, its own reply starts nothing, and the role file says how it answers, under tests.

## Notes
