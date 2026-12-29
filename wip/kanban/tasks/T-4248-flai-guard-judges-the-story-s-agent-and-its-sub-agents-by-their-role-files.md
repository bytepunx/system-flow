---
id: T-4248
type: task
nature: feature
title: flai guard judges the story's agent and its sub-agents by their role files' grants above the floor, with every verdict unchanged on the baseline
status: backlog
parent: S-1002
owner: alex
created: 2026-12-17T21:13:11Z
updated: 2026-12-29T23:00:02Z
transitions: []
stream: S-1002
tags: [cli]
touches: [flai/internal/guard/guard.go, flai/internal/guard/guard_test.go, flai/internal/guard/call.go, flai/internal/guard/call_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_tables.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/subagents_test.go, flai/internal/guard/writes.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md, flai/cmd/guard_roles_test.go]
after: [T-4247]
---
# T-4248 flai guard judges the story's agent and its sub-agents by their role files' grants above the floor, with every verdict unchanged on the baseline

## Work

Make `Decide` in `call.go` judge a served story's agent, and `asSubAgent` each sub-agent, by the entries of the project's role file, else the baseline, with the floor checked first in Go. Reuse `judge`, `toolHolds`, and `commandHolds` from `flai/internal/guard/roles.go`. Remove from `guard_tables.go` and `guard_rules.go` what the files now hold. Make a refusal name the role file and the entry that would allow the call, or say the floor refuses it. Run the existing story agent and sub-agent cases against the baseline files with every verdict unchanged. Add a test where a grant in a project's `story.md` allows a call with no Go change, and one where a floor call is refused. Waits for T-4247, whose baseline grants it reads.

## Done when

- Every guard test passes unchanged, and the new tests pass.
- Tests cover a project with no role file, judged by the baseline, and one whose file does not parse, where the floor still holds and the refusal names the file.

## Notes
- Planner (planner-S-1002, 2026-12-29), from the code. Each point follows S-0997's ADR where it says otherwise:
  - **Which copy.** Read the role files as the main branch has them, never the worktree's copy, which the story's agent may edit to widen its own grants. `guardProject` in `flai/cmd/guard.go` opens the worktree. A story's container mounts the main checkout's `.git` and no `design/` (ADR-0246, ADR-0253), so read them with git, as `git show <main>:<path>`. `storygit.MainBranch` names the branch, and `roles.Parse` shows the shape for a reader that takes the content. Test that a copy changed in the worktree alone grants nothing.
  - **Sub-agents with no role file.** `general-purpose`, the fork, `Explore`, `Plan`, and an unnamed sub-agent have none. The task sub-agents are among them. Keep today's rules in Go for these, `subAgent` in `guard.go`, and test one.
  - **Whose sub-agents.** A strategic role's explorer or verifier passes through `asSubAgent` too, so it is held to the same files. `cmd/guard.go` loads no role file for a sub-agent's call today.
  - **Who is not held.** A session with no `FLAI_STORY` is the operator's own and stays as it is. `TestOtherRolesAreDecidedAsBefore` lets it run `flai accept`. Its cases name the roles `story` and `verify` with no story too, so key the floor on `FLAI_STORY`, not on the role's name.
  - **The floor is wider than today's Go.** For a story's agent, `Decide` refuses the MCP tools `accept`, `resolve`, and `release_publish`, but not `git push`, `flai push`, `flai release`, or `flai accept` on a command line. Criterion 2 puts acceptance, push, and publish in the floor, so add them, with a test each. No existing case has a story's agent run one.
  - **Do not reuse `held.rules()` whole.** Its git rule, `gitWrite` in `push.go`, allows a commit only outside this project, and its `role: true` refuses a program the guard cannot read. `TestTheStorysAgentIsNotRefusedAScriptItCannotRead` and the cases in `guard_expansion_test.go` need the story's agent let through there. `push.go` itself needs no change.
  - `guardedProject` in `flai/cmd/guard_roles_test.go` makes a project with role files, so the tests of a project's own `story.md` belong there. Its project has no git history yet.
