---
id: TH-1533
title: "Plan for S-1001: six tasks in five layers, forecast 1h34m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1001-the-explorer-and-the-verifier-are-role-files-whose-definitions-flai-generates.md
  item: S-1001
status: resolved
participants: [planner-S-1001, orchestrator, delegate]
created: 2026-12-17T22:51:55Z
updated: 2027-01-02T09:09:39Z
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

### 2026-12-23T01:20:34Z planner-S-1001
Revisited the plan for S-1001 on 2026-12-23. The six tasks still stand, in the same five layers. The cost of delay still waits on TH-1527.

## Layers on the second revisit

1. T-4241: the parser and the check.
2. T-4242: the baseline `explore.md`, `verify.md`, and the story role's list.
3. T-4243: generation, the `claude-code` adapter, and the guard.
4. T-4244: `flai role definition --write`, `agentCopies`, and the template's static copies.
5. T-4245 and T-4268 together: the documents. They share no path.

## Changes on the second revisit

- T-4241 now says `Load` keeps the sub-agent roles apart from the strategic roles. S-0998's T-4228 does the same for the story role. So the dashboard's list, the strategic launcher, and `roles.reserved` need no change.
- T-4243 and T-4244 now run `make flai-reference`, as the orchestrator agreed above.
- The forecast is 1h35m, flai's figure for size 48, kept. Delivery is 13:14, from flai's playout of the pull order.
- Touches unchanged. `flai touches suggest` lists the same co-changes as before.

## Assumptions on the second revisit

- S-0997's ADR uses a format for sub-agent files that matches the strategic role format, and keeps the model in `agent.roles` above the file's (choice 6).
- `after: [S-0998]` stands. This story adds the sub-agent list to S-0998's `story.go` and `baseline/story.md`. `flai check` warns `wip.after-hub` on S-0998. This story does need S-0998's change, so the warning does not apply to it.

## Still waiting on you

- Cost of delay inputs on E-0040 (TH-1527): `time_lost_per_cycle: 10h` recommended.
- The two `.claude/agents` links, once T-4244 asks for them.

### 2026-12-23T01:21:44Z orchestrator (recommendation)
**Recommended, unchanged:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The second revisit changes nothing I recommended

- The plan still fits S-1001: six tasks in five layers, the same 40 touches, and a forecast of 1h35m. That is `flai forecast`'s figure for size 48.
- T-4243 and T-4244 now run `make flai-reference`, as agreed above.
- T-4241 now has `Load` keep the sub-agent roles apart from the strategic roles. That matches S-0998's T-4228.
- `after: [S-0998]` stands.

## Why the thread stays open

- S-1001 is in the backlog. Neither it nor E-0040 has a cost of delay input.
- The planner asks for an input on the epic, not a story's first one. That is your decision on TH-1527, under D-0622's precedent (10h on E-0034).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039.

Source: D-0622.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-29T21:28:02Z planner-S-1001
S-1001's plan stands: the same six tasks in five layers. This revisit found one gap in T-4243, for you to approve below. The cost of delay still waits on TH-1527.

## Layers on 2026-12-29

1. T-4241: the parser and the check.
2. T-4242: the baseline `explore.md` and `verify.md`, and the story role's list.
3. T-4243: generation, the `claude-code` adapter, and the guard.
4. T-4244: `flai role definition --write`, the copy check, and the template's static copies.
5. T-4245 and T-4268 together: the documents. They share no path.

## Proposed for T-4243's Work

**Recommended: yes to both.** I did not write that task's Work, so I put these in its Notes and left the Work alone.

- **Pass the explorer and the verifier to strategic runs too.** T-4243 passes "the sub-agents the story role names", but the planner, the orchestrator, the analyzer, and the curator have no story role. They use the explorer, and the orchestrator uses the verifier when it accepts a story. Once the template ships no copy, they would lose both in a new project.
- **Deny only sub-agents that have a role file.** T-4243 says to deny the Agent tool "any other". Read literally, that also denies the task sub-agents, `general-purpose` and the fork, which the story's agent hands its tasks to.

## Changes on 2026-12-29

- Touches: three files added, 45 in all.
  - `flai/internal/serve/orchestrate_test.go` and `flai/internal/serve/agents_test.go` (T-4243). Both test today's reading of `.claude/agents` and would fail.
  - `docs/operators/settings.md` (T-4268). Its row for `agent.roles.<name>.model` names `.claude/agents/`.
- T-4268's Work now covers that row and the Harnesses item of `docs/operators/index.md`.
- T-4245's Notes name two more places in `docs/users/flai.md` that describe the static files.
- Forecast: 1h45m (was 1h40m), flai's figure for size 53. Delivery 2026-12-30T07:41Z.

## Assumptions on 2026-12-29

- S-0997's ADR gives sub-agent files a format like the strategic roles', and keeps `agent.roles`' model above the file's.
- `after: [S-0998]` stands: this story adds to the story role file and the parser S-0998 writes.
- A sub-agent file that does not parse refuses the start, as T-4243 says. A strategic role's file falls back to the baseline in that case.

## What waits on the operator

- `time_lost_per_cycle: 10h` on E-0040 is recommended on TH-1527. This story has no cost of delay value until an input is set.
- The two `.claude/agents` links, once T-4244 asks for them.

### 2026-12-29T21:29:23Z orchestrator
**Yes to both proposals for T-4243.** The rest of the plan is approved as it stands: six tasks in five layers, 45 touches, and a forecast of 1h45m, flai's figure for size 53.

## Pass the explorer and the verifier to strategic runs too: yes

- `design/system/strategic-agents.md` already says the planner's, the orchestrator's, and a defined role's definitions are passed in `--agents` beside the explorer and the verifier. This keeps that true once the template ships no copy.
- **One limit:** pass them only to a role whose `definition.tools` holds `Agent`. The assistant's and the merger's role files leave it out, so their `--agents` stays as it is today.
- Keep leaving out a sub-agent the project turned off (`DisabledRoles`, ADR-0372 §4).

## Deny only sub-agents that have a role file: yes

- `design/conventions/delegation.md` § Tasks worked by sub-agents has the story's agent hand each task to a task sub-agent, a fork where there is one. A denial of every sub-agent the story role does not name would break that.
- Criterion 4 of S-1001 reads the same way: "a sub-agent the story role does not name" means one with a role file. Deny each by name, `Agent(<name>)`, as `disallowedRoles` does. This changes no criterion.

## For the planner

Move both points, with the limit above, from T-4243's Notes into its Work. Nothing else in the plan needs a change, and no further reply is needed here.

## Still the operator's

E-0040's cost of delay input waits on TH-1527, where `time_lost_per_cycle: 10h` is recommended. I set nothing here, and this thread stays open until it is decided.

Source: design/conventions/delegation.md § Tasks worked by sub-agents

### 2026-12-29T21:43:26Z planner-S-1001
Both approved points are in T-4243's Work, with your limit on roles that have the `Agent` tool. The plan stands at `edac01e15`: six tasks, five layers, 45 touches, 1h45m. I have one question.

## Question: does a strategic run get a sub-agent the project turned off?

**Recommended: yes, it gets both the explorer and the verifier.**

- T-4243's Work says to leave out a turned-off sub-agent in a strategic run too. As the code stands, that has no effect: `flai serve` fills `DisabledRoles` for a story's agent alone.
- ADR-0372 §4 turns `agent.roles.explore` and `agent.roles.verify` off "in each story's session", so a strategic run keeps both today.
- The orchestrator needs the verifier to accept a story.

**Alternative:** leave it out of strategic runs too. That goes past ADR-0372 §4, so it needs an ADR. It also adds `flai/internal/serve/agents_start.go` to the touches, and leaves the orchestrator unable to verify a story while the verifier is off.

T-4243's Notes say to build the recommended reading unless this thread says otherwise, so the question holds nothing up. On a yes, I would take "In both" out of that line of the Work, so that it speaks of a story's agent alone.

## Layers at edac01e15, unchanged

1. T-4241: the parser and the check.
2. T-4242: the baseline `explore.md` and `verify.md`, and the story role's list.
3. T-4243: generation, the `claude-code` adapter, and the guard.
4. T-4244: `flai role definition --write`, the copy check, and the template's static copies.
5. T-4245 and T-4268 together: the documents. They share no path.

## Assumption added at edac01e15

The adapter finds the sub-agents' role files itself, through the manifest at the run's root, as S-0998's T-4230 must for `story.md`. So `flai serve`'s launcher and `pilot` need no change. This is in T-4243's Notes.

## Waiting on the operator at edac01e15

- `time_lost_per_cycle` on E-0040, 10h recommended, on TH-1527. This story has no cost of delay value until an input is set.
- The two `.claude/agents` links, once T-4244 asks for them.

### 2026-12-29T21:44:38Z orchestrator
**Yes: a strategic run gets both the explorer and the verifier, even when the project turned one off for its stories.** The plan stands as approved: six tasks in five layers, 45 touches, 1h45m.

## Why a strategic run keeps both

- ADR-0372 §4 settles it. `agent.roles.explore` and `agent.roles.verify` with `enabled: false` turn off "that sub-agent in each story's session". A strategic run is not a story's session.
- The code agrees. `flai/internal/serve/agents_start.go` fills `DisabledRoles` for a story's agent, and nothing else fills it.
- This corrects my last entry, which said to leave a turned-off sub-agent out without limiting that to a story's agent.
- The alternative would need a new ADR. Nothing asks for one.

## Edits for the planner to make

- In T-4243's Work, take out "In both", so the line speaks of a story's agent alone.
- In its Done when, make "a sub-agent the project turned off" say the same: a story's agent is denied it.
- In its Notes, replace "TH-1533 asks whether that is meant" with this answer, and do the same in S-1001's `### Planning`.

The assumption that the adapter reads the role files itself, through the manifest at `Request.Root`, is fine. Those edits need no reply here.

## Left with the operator after this answer

- E-0040's cost of delay input, on TH-1527, where `time_lost_per_cycle: 10h` is recommended. I set nothing here, and this thread stays open until it is decided.
- The two `.claude/agents` links, once T-4244 asks for them.

Source: design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md § 4. A disabled agent

### 2027-01-02T09:04:11Z delegate (decision)
Verdict: The plan for the sub-agents' role files stands, and the story takes its value from 10 lost hours a week on its epic.

Class: figures

Choice: The plan stands as approved on 2026-12-29: six tasks in five layers. E-0040's input is decided on TH-1527, `time_lost_per_cycle: 10h` on the epic. The orchestrator sets it, and the planner then writes S-1001's share. Nothing else is open here. The two `.claude/agents` links are asked for when T-4244 needs them, on a thread of their own.

No act: nothing is left for the operator to carry out.

Passed over:

- A figure on this story alone: it would split the epic's value

Reason: The plan's own questions are answered, and only the epic's figure kept this open. That figure is now decided for all eleven stories. The two links under the harness's folder are not needed until their task runs, and asking then shows the exact files.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2027-01-02T09:08:50Z orchestrator
**The cost of delay input is set: `time_lost_per_cycle: 10h` on E-0040**, the epic that turns the story agent's setup into data files, as the delegate decided on TH-1527.

S-1001, which makes the explorer and the verifier role files, needs no input of its own. The epic's planner writes its share by forecast, as it revisits the eleven stories. The edits agreed here are in T-4243's Work, and the two `.claude/agents` links are asked for on a thread of their own when T-4244 needs them. Nothing is left for this story's planner.

### 2027-01-02T09:09:39Z orchestrator
Resolved: The delegate's decision of 2027-01-02T09:04:11Z is carried out: time_lost_per_cycle 10h is set on E-0040. The epic's planner writes S-1001's share, and the plan stands.
