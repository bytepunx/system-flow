---
id: T-4248
type: task
nature: feature
title: flai guard judges the story's agent and its sub-agents by their role files' grants above the floor, with every verdict unchanged on the baseline
status: backlog
parent: S-1002
owner: alex
created: 2026-12-17T21:13:11Z
updated: 2027-01-02T09:18:51Z
transitions: []
stream: S-1002
tags: [cli]
touches: [flai/internal/guard/guard.go, flai/internal/guard/guard_test.go, flai/internal/guard/call.go, flai/internal/guard/call_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/guard/guard_rules.go, flai/internal/guard/guard_tables.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/subagents_test.go, flai/internal/guard/writes.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md, flai/cmd/guard_roles_test.go, flai/cmd/mcp_judge.go, flai/cmd/mcp_judge_test.go, flai/internal/guard/mcpbearer.go, flai/internal/guard/mcpbearer_test.go, flai/cmd/mcp_http.go]
after: [T-4247]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 22
          cache_read: 118408
          cache_write: 35715
          cost: 0.1976
---
# T-4248 flai guard judges the story's agent and its sub-agents by their role files' grants above the floor, with every verdict unchanged on the baseline

## Work

Make `Decide` in `call.go` judge a served story's agent, and `asSubAgent` each sub-agent, by the entries of the project's role file, else the baseline, with the floor checked first in Go. Reuse `judge`, `toolHolds`, and `commandHolds` from `flai/internal/guard/roles.go`. Remove from `guard_tables.go` and `guard_rules.go` what the files now hold. Make a refusal name the role file and the entry that would allow the call, or say the floor refuses it. Run the existing story agent and sub-agent cases against the baseline files with every verdict unchanged. Add a test where a grant in a project's `story.md` allows a call with no Go change, and one where a floor call is refused. Waits for T-4247, whose baseline grants it reads.

## Done when

- Every guard test passes unchanged, and the new tests pass.
- Tests cover a project with no role file, judged by the baseline, and one whose file does not parse, where the floor still holds and the refusal names the file.

## Notes
- Planner (planner-S-1002, 2026-12-29, revised 2026-12-31), from the code. Each point follows S-0997's ADR where it says otherwise:
  - **Which copy.** As confirmed on TH-1534, read the role files as the main branch has them, never the worktree's copy, which the story's agent may edit to widen its own grants. `guardProject` in `flai/cmd/guard.go` opens the worktree. A story's container mounts the main checkout's `.git` and no `design/` (ADR-0246, ADR-0253), so read them with git, as `git show <main>:<path>`. `storygit.ReadProjectMain` names the project's main branch, even while the main checkout is on another. `roles.Parse` shows the shape for a reader that takes the content. Test that a copy changed in the worktree alone grants nothing, nor one changed in the main checkout and not committed.
  - **The HTTP MCP server's judge.** Since S-1086 (ADR-0413), `mcpJudge` in `flai/cmd/mcp_judge.go` decides on a run's tool calls before the tool runs, with a `Guard` it builds itself. It reads a role file only when `guard.HeldByFile` says so, which is false for a story's agent. Load the story role's file there as the hook does, through one function both call, or a grant in `story.md` holds in one and not in the other. Test in `mcp_judge_test.go` that a tool `story.md` grants reaches the tool, that one it does not list is refused naming the file, and that a file that does not parse leaves the reads alone, as ADR-0413 §4 has it.
  - **Do not make `HeldByFile` true for a story's agent.** `Decide` and `bearer` in `mcpbearer.go` go by it, and it loads the file a strategic role is held to. The refusal below goes by `FLAI_STORY` instead.
  - **The bearer and `flai mcp`.** The floor refuses a story's agent both, as the delegate confirmed on TH-1534 on 2027-01-02. `Decide` refuses it neither today, and S-1002's criterion 3 names the exception. The changes:
    - Key both refusals on `FLAI_STORY`, as the rest of the floor.
    - In `mcpbearer_test.go`, move "the story's agent" from the `free` sessions of `bearerSessions` to the `held` ones. `TestNoRoleRunsFlaiMCP` then covers `flai mcp`, `flai mcp token`, and `flai mcp http` for it too.
    - The guard cannot refuse the harness's Read tool on the token's file (I-0590), so leave that gap to the ADR.
  - **When git cannot read the main branch**, as in a project with no commit yet. Assumed: the story's agent is held to the baseline, with a warning, as `guardRole` holds a built-in role in a project it cannot read. The projects of the existing tests in `flai/cmd` (`tempProject`) have no git history, so their verdicts rest on it. A file main does not have is not a failure: it means the baseline.
  - **Sub-agents with no role file.** `general-purpose`, the fork, `Explore`, `Plan`, and an unnamed sub-agent have none. The task sub-agents are among them. As confirmed on TH-1534, keep today's rules in Go for these, `subAgent` in `guard.go`, and test one.
  - **Whose sub-agents.** A strategic role's explorer or verifier passes through `asSubAgent` too, so it is held to the same files. `cmd/guard.go` loads no role file for a sub-agent's call today.
  - **Who is not held.** A session with no `FLAI_STORY` is the operator's own and stays as it is. `TestOtherRolesAreDecidedAsBefore` lets it run `flai accept`. Its cases name the roles `story` and `verify` with no story too, so key the floor on `FLAI_STORY`, not on the role's name, as confirmed on TH-1534.
  - **The floor is wider than today's Go.** For a story's agent, `Decide` refuses the MCP tools `accept`, `resolve`, and `release_publish`, but not `git push`, `flai push`, `flai release`, or `flai accept` on a command line. Criterion 2 puts acceptance, push, and publish in the floor, so add them, with a test each. No existing case has a story's agent run one. `flai release --evaluate` only reads, and stays allowed.
  - **Do not reuse `held.rules()` whole.** Its git rule, `gitWrite` in `push.go`, allows a commit only outside this project, and its `role: true` refuses a program the guard cannot read. Since S-1087, `shellWrite` in `roles.go` also refuses code the guard cannot read (ADR-0414). `TestTheStorysAgentIsNotRefusedAScriptItCannotRead` and the cases in `guard_expansion_test.go` need the story's agent let through there. `push.go` itself needs no change.
  - `guardedProject` in `flai/cmd/guard_roles_test.go` makes a project with role files, so the tests of a project's own `story.md` belong there. Its project, and `newJudgedLab`'s in `mcp_judge_test.go`, have no git history yet.
- Planner (planner-E-0040, 2027-01-02): leave the rules that `Decide` runs before a role's. `threadAnswers` in `decides.go`, the delegate's classes in `classes.go`, and the preferences in `preferences.go` refuse every session `flai serve` started, in Go (ADR-0433). They are part of the floor already, and their tests pass unchanged.
- Planner (planner-S-1002, 2027-01-02): the help of `flai mcp http` in `flai/cmd/mcp_http.go`, now among the touches, says that a story's agent "keeps its own" tools. Say there that it is held to its role file too, and generate `docs/users/flai-reference.md` again.
