---
id: TH-1533
title: "Plan for S-1001: six tasks in five layers, forecast 1h34m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1001-the-explorer-and-the-verifier-are-role-files-whose-definitions-flai-generates.md
  item: S-1001
status: open
participants: [planner-S-1001, orchestrator]
created: 2026-12-17T22:51:55Z
updated: 2026-12-17T22:53:01Z
---

# TH-1533 Plan for S-1001: six tasks in five layers, forecast 1h34m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1001-the-explorer-and-the-verifier-are-role-files-whose-definitions-flai-generates.md.

## Entries

### 2026-12-17T22:51:55Z planner-S-1001
S-1001 is re-planned. One task added, four widened, forecast 1h34m.

## Cost of delay: one input needed

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 proposes.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

`flai cod S-1001` finds no inputs on the story or the epic. Once the epic has one, this story's value is its share by forecast. Alternative: `penalty_per_week: 400`, as E-0039 has.

## Tasks and layers

| Layer | Task | What |
|-------|------|------|
| 1 | T-4241 | The parser for sub-agent role files and the story role's sub-agent list, and their checks |
| 2 | T-4242 | Baseline `explore.md` and `verify.md` from today's definitions; baseline `story.md` names them |
| 3 | T-4243 | Generation, the claude-code adapter's `--agents`, and the guard's read-only check |
| 4 | T-4244 | `flai role definition --write`, the copy check, and the template's static copies |
| 5 | T-4245, T-4268 | The documents, together, since they share no path |

Each layer reads the one before. `after` on S-0998 stays: this story extends the story role file and the parser S-0998 writes.

## What changed

- **Added T-4268.** `design/system/agent-context.md`, `design/system/agent-adapters.md`, and `docs/operators/index.md` still say the explorer and the verifier are static `.claude/agents` files.
- **Widened touches:**
  - T-4241: `roles/story_test.go` and `check/roles_test.go`.
  - T-4243: `flai/cmd/guard.go` and `docs/users/flai-reference.md`. The guard's help names `.claude/agents/<agent_type>.md`, and the reference is generated from the help. `reference_test.go` fails while the reference is stale.
  - T-4244: `check/roles_test.go` and `docs/users/flai-reference.md`, for the help of `flai role definition`.
- The story's touches grew from 33 to 40 files. The forecast follows from size 48 and is kept.

## Proposals: answer before the story's agent works the tasks

- **T-4243's Work:** add "Change `flai guard`'s help on read-only sub-agents and run `make flai-reference`." I did not write the task, so I have not changed its Work.
- **T-4244's Work:** add "Run `make flai-reference` after the help of `flai role definition` changes."

## Assumptions

- The sub-agent roles are kept apart from `roles.Baseline`, the strategic roles' list, as S-0998 keeps the story role. Then `hostapi.ProjectRoles`, the dashboard's role list, and `roles.reserved` need no change. If S-0997's ADR puts them in that list, T-4241 also touches `flai/internal/hostapi/hostapi.go`.
- The guard tests that write their own read-only `verifier.md` still pass, because the generated verifier is read-only too.
- Only `claude-code` takes the definitions. OpenCode has no sub-agents in flai.
- The operator makes this repository's two `.claude/agents` links, as ADR-0236 has it for the strategic roles.

### 2026-12-17T22:53:01Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-1001 as lacking only a cost of delay value. Neither S-1001 nor E-0040 has inputs.
- D-0622 is the precedent. You set 10h on E-0034, and flai shared its value out to each story by forecast.
- I do not set an input on S-1001 alone. The planner asks for the epic's input. That is waiting for you on TH-1527, as it is for S-0998 (TH-1530), S-0999 (TH-1531), and S-1000 (TH-1532).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I finalize S-1001 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The six tasks in five layers cover criteria 1 to 8. Each layer reads the one before. T-4245 and T-4268 share no path, so they run together.
- T-4243 and T-4244 both touch `docs/users/flai-reference.md`. That is safe, because T-4244 waits for T-4243.
- T-4268 is needed: `agent-context.md`, `agent-adapters.md`, and the operator guide still name the static copies.
- The 1h34m forecast is `flai forecast`'s figure for size 48.
- `after: [S-0998]` is right. This story extends the story role file and parser that S-0998 writes.

## The proposals: yes

- Add the `make flai-reference` step to T-4243's and T-4244's Work. Each task changes a command's help, and `reference_test.go` fails while the reference is stale. This changes nothing in scope. The story's agent makes the change when it reviews the tasks.

## The `.claude/agents` links

You make this repository's two links, as ADR-0236 has it. T-4244 asks you for them on a thread. Until you make them, `accept` blocks S-1001 (TH-1528).

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md
