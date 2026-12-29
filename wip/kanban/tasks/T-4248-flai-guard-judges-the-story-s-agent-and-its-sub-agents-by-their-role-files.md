---
id: T-4248
type: task
nature: feature
title: flai guard judges the story's agent and its sub-agents by their role files' grants above the floor, with every verdict unchanged on the baseline
status: backlog
parent: S-1002
owner: alex
created: 2026-12-17T21:13:11Z
updated: 2026-12-29T21:19:15Z
transitions: []
stream: S-1002
tags: [cli]
touches: [flai/internal/guard/guard.go, flai/internal/guard/guard_test.go, flai/internal/guard/call.go, flai/internal/guard/call_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_tables.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/subagents_test.go, flai/internal/guard/writes.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md]
after: [T-4247]
---
# T-4248 flai guard judges the story's agent and its sub-agents by their role files' grants above the floor, with every verdict unchanged on the baseline

## Work

Make `Decide` in `call.go` judge a served story's agent, and `asSubAgent` each sub-agent, by the entries of the project's role file, else the baseline, with the floor checked first in Go. Reuse `judge`, `toolHolds`, and `commandHolds` from `flai/internal/guard/roles.go`. Remove from `guard_tables.go` and `guard_rules.go` what the files now hold. Make a refusal name the role file and the entry that would allow the call, or say the floor refuses it. Run the existing story agent and sub-agent cases against the baseline files with every verdict unchanged. Add a test where a grant in a project's `story.md` allows a call with no Go change, and one where a floor call is refused. Waits for T-4247, whose baseline grants it reads.

## Done when

- Every guard test passes unchanged, and the new tests pass.
- Tests cover a project with no role file, judged by the baseline, and one whose file does not parse, where the floor still holds and the refusal names the file.

## Notes
