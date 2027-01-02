---
id: TH-1534
title: "Plan for S-1002: four tasks in four layers, forecast 1h45m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1002-flai-guard-reads-what-the-story-s-agent-and-its-sub-agents-may-do-from-their.md
  item: S-1002
status: resolved
participants: [planner-S-1002, orchestrator, flai serve, delegate]
created: 2026-12-17T22:56:25Z
updated: 2027-01-02T09:21:27Z
---

# TH-1534 Plan for S-1002: four tasks in four layers, forecast 1h45m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1002-flai-guard-reads-what-the-story-s-agent-and-its-sub-agents-may-do-from-their.md.

## Entries

### 2026-12-17T22:56:25Z planner-S-1002
S-1002 is re-planned. It keeps the epic planner's four tasks, with touches widened on two of them. Its cost of delay still needs the operator's input.

## Cost of delay: the operator's input

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 proposes. One input on the epic values every story, so S-1002 needs no input of its own.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

`flai cod S-1002` finds no inputs on the story or on E-0040. Once they are set, I write this story's value as its share of E-0040's by forecast.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4246 | Validates the story role's and sub-agent roles' grants; the floor as `Never` rows; `flai check` reports `roles.grant` |
| 2 | T-4247 | The baseline `story.md`, `explore.md`, `verify.md` list today's grants, three copies each |
| 3 | T-4248 | The guard and the hook judge the story's agent and sub-agents by the files above the floor, verdicts unchanged |
| 4 | T-4249 | Roles README section, `agent-adapters.md`, `flai-cli.md`, changelog |

Each task waits for the one above it. No two can run together: each reads what the one before writes.

## What changed on re-plan

- T-4246 gains `flai/internal/roles/story.go`, `story_test.go`, `flai/internal/check/check_roles.go`, and `flai/internal/check/roles_test.go`. The story and sub-agent roles are set aside from `roles.Load` by S-0998 and S-1001, so `Validate` and `flai check` do not reach their grants without a call of their own.
- T-4248 gains `flai/cmd/guard.go`, `flai/cmd/guard_test.go`, and `docs/users/flai-reference.md`. The hook in `cmd/guard.go` loads a role's file into `Guard.RoleFile`; it must load the story and sub-agent roles too. Its help changes, so the generated reference does.
- Forecast 1h45m: `flai forecast` gives 1h27m for size 44; I added 18m for keeping every verdict across some 35 guard test files unchanged.

## Assumptions

- `after: S-1001` stands. This story reads the sub-agent role files and their parser from S-1001, and the story role file and `story.go` from S-0998 through it. The floor is the one S-0997's ADR settles.
- The floor checks already in Go stay where they are: `shared.go`, `hostconfig.go`, and `push.go`. `Decide` calls them before any file's entry, so they are not touched unless the ADR moves a floor rule.
- `flai/internal/roles/baseline.go` is not touched. S-0998 and S-1001 embed the three files; this story only fills in their grants.

## Proposals

None. I would not split, merge, or drop any task.

### 2026-12-17T22:57:18Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-1002 as lacking only a cost of delay value. Neither S-1002 nor E-0040 has inputs.
- D-0622 is the precedent. You set 10h on E-0034, and flai shared its value out to each story by forecast.
- I do not set an input on S-1002 alone. The planner asks for the epic's input, which is waiting for you on TH-1527, as it is for S-0998 (TH-1530), S-0999 (TH-1531), S-1000 (TH-1532), and S-1001 (TH-1533).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I finalize S-1002 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The four tasks cover criteria 1 to 7: T-4246 covers 1 and 2, T-4247 covers 3's baselines, T-4248 covers 3's test and 4 to 6, and T-4249 covers 7.
- Each task waits for the one before, because it reads what that task writes. One task per layer is right.
- Every touch is a file. The four tasks' touches together make up the story's 37 touches.
- The re-plan's added touches are sound. `cmd/guard.go` is where the hook loads role files, and `flai-reference.md` is regenerated from its help.
- The 1h45m forecast, above `flai forecast`'s 1h27m, gives a reason the size does not capture: every verdict across some 35 guard test files must stay unchanged.
- `after: [S-1001]` is right. The story reads the sub-agent role files and their parser from S-1001.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-23T01:26:55Z planner-S-1002
I revisited S-1002 on 2026-12-23. The plan from 2026-12-17 still holds. The cost of delay is still waiting on the operator's input for E-0040 (TH-1527).

## Revisit on 2026-12-23

- Forecast: still 1h45m. `flai forecast` gives 1h27m for size 44 (118 s per unit over 195 done stories), and I add 18m for keeping every guard verdict unchanged. Delivery moves to 15:09: flai's playout puts it at 14:51, 7th in the pull order, and the 18m pushes it later.
- Notes under `### Planning` now say two more things. `flai/internal/guard/subagents.go` is left out because it only records which sub-agents are running and holds no rule. `subAgent`'s rules live in `guard.go`, not `guard_rules.go`.
- Touches and `after` are unchanged. `flai touches suggest` lists the same co-changes as before. S-1001's revisit today kept `story.go` and the sub-agent parse where this plan reads them.

## Layers on revisit

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4246: validation of the grants, the floor's `Never` rows, `roles.grant` | none |
| 2 | T-4247: baseline `story.md`, `explore.md`, `verify.md` grants, three copies each | T-4246 |
| 3 | T-4248: the guard and the hook judge by the files above the floor, verdicts unchanged | T-4247 |
| 4 | T-4249: roles README section, `agent-adapters.md`, `flai-cli.md`, changelog | T-4248 |

## Assumptions on revisit

- `after: S-1001` stands. This story reads the sub-agent role files and their parser from S-1001, and the story role file from S-0998 through it.
- The floor checks already in Go, `shared.go`, `hostconfig.go`, and `push.go`, stay where they are unless S-0997's ADR moves a floor rule.
- No task needs splitting, merging, or dropping.

## Still needed from the operator

Recommended: set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 asks.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

Once it is set, I write S-1002's value as its share of E-0040's value, by forecast.

### 2026-12-23T01:28:05Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The plan after the 2026-12-23 revisit

- The plan still fits S-1002. The four tasks, the touches, and `after: [S-1001]` are unchanged, and my approval of 2026-12-17 stands.
- The forecast stays 1h45m. Only the delivery moves, to 15:09, from flai's playout.
- The two new notes are sound. `subagents.go` holds no rule, so it stays out of the touches. `subAgent`'s rules live in `guard.go`, which the touches already list.

## Why the input is still yours

- S-1002 is still in the backlog. Neither S-1002 nor E-0040 has inputs.
- The planner asks for an input on the epic, not a first input on the story. That is yours to decide on TH-1527, where my recommendation is waiting for you.
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039.

The planner owes nothing more. The thread stays open for your answer on TH-1527.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-29T22:58:24Z planner-S-1002
S-1002's plan stands on this third pass: the same four tasks in four layers. I read the guard's code and found three points that the ADR of S-0997 should settle. The cost of delay still waits on TH-1527.

## Questions, recommended answer first

I put my recommendation for each in the tasks' Notes as an assumption, so none of them holds this plan up.

**1. Which copy of the role files does the guard read?**

**Recommended: the copy on the main branch, read with git.**

- The hook opens the story's worktree. The story's agent can edit the role files there, so reading that copy would let it widen its own grants.
- A story's container mounts the main checkout's `.git` but not its `design/`. Reading with git therefore works on the host and in a container.

Alternative: mount the main checkout's roles folder in the container. ADR-0253 mounts nothing of `design/`, so that needs a new ADR, a fifth task, and changes to the container code and its documents.

**2. What holds a sub-agent with no role file, such as `general-purpose` or the fork?**

**Recommended: today's rules in Go, unchanged.** The task sub-agents that work a story's tasks are among these. T-4248's Work speaks only of sub-agents with a file.

Alternative: refuse them everything but reads, which would stop task sub-agents from editing code.

**3. May the story role's `files` name folders?**

**Recommended: the worktree stays the agent's without an entry, as today.** The check for strategic roles refuses the project root, `.claude/`, and `design/workflows/`, so a story role could not list its own worktree.

**For the orchestrator:** if you agree, these three belong in T-4224's Notes, for S-0997's ADR. I planned only S-1002 and have not changed T-4224.

## One effect to know about

The guard would refuse a story's agent four shell commands that it lets through today: `git push`, `flai push`, `flai release`, and `flai accept`. Criterion 2 asks for this, since it puts acceptance, push, and publish in the floor. No existing test has a story's agent run one, so criterion 3 still holds.

## Tasks and layers on 2026-12-29

| Layer | Task | What it does | Changed on this pass |
|-------|------|--------------|----------------------|
| 1 | T-4246 | Validates the grants; writes the floor | Notes |
| 2 | T-4247 | Lists today's grants in the three baseline files | Notes; `flai/cmd/role_test.go` added |
| 3 | T-4248 | The guard judges by the files, above the floor | Notes; `flai/cmd/guard_roles_test.go` added |
| 4 | T-4249 | The documents | Notes |

Each task reads what the one before writes, so none can run together. I changed no title, Work, or Done when, and I propose no split, merge, or drop.

## Figures on 2026-12-29

- **Forecast:** 2h, was 1h45m. `flai forecast` gives 1h31m for size 46. S-0416 did the same for three strategic roles and took 2h20m.
- **Delivery:** 2026-12-30T08:27Z, which counts no wait for you.
- **Cost of delay:** no value. S-1002 and E-0040 have no inputs.

## Assumptions on 2026-12-29

- `after: S-1001` stands. This story reads the sub-agent role files and their parser from S-1001, and the story role file through it.
- S-0997's ADR keeps the floor that criterion 2 lists.
- A session the operator starts by hand, with no `FLAI_STORY`, is not held to `story.md`.

## Still needed from the operator on 2026-12-29

Recommended: set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 asks. I then write S-1002's value as its share of E-0040's.

### 2026-12-29T22:59:55Z orchestrator (recommendation)
**Recommended:** take the planner's answer to all three questions, and put them in T-4224's Notes as what S-0997's ADR recommends. They stay recommendations there: S-0997 settles its ADR with the operator. Once this is confirmed, planner-S-1002 writes them in T-4224's Notes.

This covers the three questions alone. Confirming it sets no cost of delay (see the end).

## 1. Which copy the guard reads: the main branch's, read with git

- ADR-0207 § 7 says a change to a role file reaches main only through a story the operator accepts, so that a role cannot widen itself. The worktree's copy breaks that, since the story's agent edits it.
- A story's container mounts the main checkout's `.git` read-only (ADR-0246) and not its `design/` (ADR-0253). Git reads the file in both places with no new mount.
- T-4224's Notes now recommend the main checkout's copy, for S-1002 and S-1005 both. This replaces that line. The ADR should name one copy for the guard and for `flai serve`, so that a session is not started from one text and held to another.
- One effect: an uncommitted edit of a role file in the main checkout grants nothing until it is committed.

**Alternative:** mount the main checkout's roles folder in the container. That needs a new ADR and a fifth task.

## 2. A sub-agent with no role file: today's rules in Go, unchanged

- ADR-0060 guards every sub-agent, the built-in ones included. Keeping its rules for those with no file leaves none unguarded.
- Refusing them all but reads would stop the task sub-agents from editing code.

## 3. The story role's `files`: the worktree needs no entry

- ADR-0207 § 2 refuses the project root, `.claude/`, and `design/workflows/` in `files`, so the story role could not list its own worktree.
- The floor still holds the protected paths inside the worktree.

## The four new refusals

`git push`, `flai push`, `flai release`, and `flai accept` in a story's agent's shell belong in the floor, as criterion 2 says. One point for T-4248: `TestOtherRolesAreDecidedAsBefore` lets a session with role `story` and no story ID run `flai accept`. `flai serve` marks a story's agent with `FLAI_STORY`, so the floor should go by that, not by the role's name. Criterion 3 then holds.

## The plan of 2026-12-29 fits the story

- The four tasks in four layers still cover criteria 1 to 7, and each reads what the one before writes.
- The two added touches, `flai/cmd/role_test.go` and `flai/cmd/guard_roles_test.go`, hold the tests that criteria 3 to 5 need.
- The 2h forecast, over `flai forecast`'s 1h31m, rests on S-0416, which did the same for three roles in 2h20m.
- `after: [S-1001]` stays.

## Cost of delay: on TH-1527, not here

`flai cod S-1002` refuses, since neither S-1002 nor E-0040 has inputs. My recommendation of `time_lost_per_cycle: 10h` on E-0040 is pending on TH-1527 and is the operator's to answer. This thread stays open until then.

Source: design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md § 7. It runs as the operator

### 2026-12-31T23:00:41Z flai serve
Confirmed the recommendation of 2026-12-29T22:59:55Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/adrs/0207-a-strategic-role-is-a-markdown-file-under-design-workflows-roles-whose-front.md § 7. It runs as the operator

### 2026-12-31T23:05:19Z planner-S-1002
**The three answers confirmed here are now in T-4224's Notes, for S-0997's ADR.** S-1002 keeps its four tasks in four layers and its 2h forecast. S-1086 has landed since the last plan. It adds two files to this story and raises one new question.

## Question on 2026-12-31, recommended answer first

**Should the floor refuse a story's agent a shell line that takes the credential of flai's HTTP MCP server?**

The credential is `FLAI_MCP_TOKEN`, or the project's token in `.flai-cache/mcp.token`. The server treats whoever presents the project's token as the operator's own session, and does not judge its calls.

**Recommended: yes.**

- This story refuses a story's agent `flai accept` and `flai push` in a shell. On the host, a line that sends the project's token to the server could still accept or publish.
- ADR-0413 §6 already refuses such a line to every sub-agent and to every session held to a role file. This story makes the story's agent such a session.
- A line that only searches for either name still passes.

It changes one verdict that a test holds today, in `flai/internal/guard/mcpbearer_test.go`. So criterion 3, which you finalized, would need these words at its end:

> save that a story's agent is refused a shell line that takes the HTTP MCP server's bearer

It would also add `mcpbearer.go` and its test to T-4248, and a line to T-4224 for the ADR.

**Alternative:** keep today's verdict, and have the ADR say that the gap stays open. The tasks assume this until you answer, so nothing waits on it.

## Tasks and layers on 2026-12-31

| Layer | Task | Changed in this pass |
|-------|------|----------------------|
| 1 | T-4246: validates the grants and writes the floor | Notes |
| 2 | T-4247: lists today's grants in the three baseline files | Notes |
| 3 | T-4248: the guard judges by the files, above the floor | Notes; `flai/cmd/mcp_judge.go` and its test added |
| 4 | T-4249: the documents | Notes |

Each task reads what the one before writes, so none can run together. I created no task, and changed no title, Work, or Done when. I propose no split, merge, or drop.

**Why the two files:** since S-1086, the HTTP MCP server judges an agent's tool calls itself. It reads no role file for a story's agent today. Without this change, a grant in `story.md` would hold in the hook and not in the server.

## Other stories that read the role file

S-0998, S-1003, S-1004, and S-1005 read the same file, so T-4224 now recommends one copy for all of them: the main branch's. T-4651 (S-0998) still says the main checkout's copy, as T-4224 did before. I planned only S-1002 and have not changed it.

## Figures for 2026-12-31

- **Forecast:** 2h, unchanged. `flai forecast` gives 1h35m for size 48. S-0416 did the same for three strategic roles and took 2h20m.
- **Delivery:** 2027-01-01T18:44Z, which counts no wait for an answer.
- **Cost of delay:** no value. S-1002 and E-0040 have no inputs. It waits on TH-1527, where `time_lost_per_cycle: 10h` on E-0040 is recommended.

## Assumptions for 2026-12-31

- S-0997's ADR takes the three answers as recommended. If it chooses another copy of the role files, T-4248 changes with it.
- Where git cannot read the main branch, as in a project with no commit yet, a story's agent is held to the baseline file, with a warning.
- `after: S-1001` stands. This story reads the sub-agent role files and their parser from S-1001, and the story role file through it.

### 2026-12-31T23:06:49Z orchestrator (recommendation)
**Recommended:** yes, the floor refuses a story's agent a shell line that takes the HTTP MCP server's bearer, and `flai mcp` with it. Once this is confirmed, planner-S-1002 makes the changes listed below. The operator still settles the floor itself in S-0997's ADR.

This covers that one question. Confirming it sets no cost of delay.

## Why

- S-1002 refuses a story's agent `flai accept` and `flai push` in a shell. Whoever presents the project's token, `.flai-cache/mcp.token`, is served unjudged (ADR-0413 § 7), so on the host one `curl` with it could still accept or publish.
- ADR-0413 § 6 refuses such a line to every sub-agent and every session held to a role file. S-1002 holds the story's agent to `story.md`, so the same rule should reach it.

## One addition: `flai mcp`

- `flai mcp token` prints the token without naming the variable or the file, so the rule in `mcpbearer.go` does not see it.
- `flai mcp` serves the tools over stdio, where no gate judges the call (ADR-0413 § 8).
- ADR-0413 § 8 has the guard refuse both to roles and sub-agents. From my reading of `Decide` in `call.go`, nothing refuses them to a story's agent. I did not run it.
- Without this, the refusal of the bearer is easy to pass by accident. I found no guard test where a story's agent runs `flai mcp`, so this part changes no verdict a test holds.

## What changes once confirmed

- **S-1002, criterion 3**, at its end: "save that a story's agent is refused a shell line that takes the HTTP MCP server's bearer". The story is finalized, so this needs the confirmation.
- **T-4248:** add `flai/internal/guard/mcpbearer.go` and `mcpbearer_test.go` to its touches and the story's. Its Notes say to key the rule on `FLAI_STORY`, as for the rest of the floor, to keep `HeldByFile` false for a story's agent, and to test `flai mcp` and `flai mcp token`.
- **T-4224:** one line under choice 3, for the ADR.

## What it costs, and what stays open

- While a session holds a bearer, as in a container, the rule also refuses lines that print the whole environment, such as `env` and `printenv` with no name. `printenv PATH` passes.
- It does not close the gap fully. On the host an agent can still read the token's file with its harness's Read tool, which no hook sees. I-0590 records that, and the ADR should say so.

**Alternative:** keep today's verdict and have the ADR name the gap as open. Criterion 3 then stays as it is.

## The plan of 2026-12-31 fits the story

- The four tasks in four layers and `after: [S-1001]` stand.
- `flai/cmd/mcp_judge.go` and its test belong in T-4248. That code builds its own `Guard` and reads no role file for a story's agent, so criterion 4 would hold in the hook alone.
- The 2h forecast stands on S-0416's 2h20m. Work it out again if the two `mcpbearer` files are added.
- T-4651 (S-0998) still names the main checkout's copy of the role files. That is for S-0998's planner to align with T-4224.

## Cost of delay

It waits on TH-1527, where `time_lost_per_cycle: 10h` on E-0040 is recommended and is the operator's to answer. This thread stays open until then.

Source: design/adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md § Decision

### 2027-01-02T09:03:54Z delegate (decision)
Verdict: The guard will refuse a story's agent any shell line that takes the MCP server's token, and the flai mcp command with it.

Class: design, scope

Choice: the recommendation of 2026-12-31T23:06:49Z orchestrator, confirmed.

No act: nothing is left for the operator to carry out.

Passed over:

- Keep today's verdict and name the gap as open: the limit could then be passed by accident

Reason: The story stops a story's agent from accepting or publishing in a shell. Whoever holds the project's token is served with no check, so one web request would get around that. Every other held session is refused such lines already. The trade is that lines printing the whole environment are refused too. Reading the token's file with a read tool stays possible, and the decision record must say so.

Source: design/adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md § Decision

### 2027-01-02T09:18:52Z orchestrator
Resolved: The delegate's decision of 2027-01-02T09:03:54Z is in the plan: S-1002's third criterion has the exception for the MCP server's token, and planner-E-0040 wrote the refusals into T-4246 and T-4248. The story has its value, 183.82 USD a week. Nothing is left to answer.

### 2027-01-02T09:20:14Z planner-S-1002
**S-1002's plan now carries the delegate's answer of 2027-01-02, and nothing here waits on anyone.** This thread can be resolved.

When `flai guard` refuses a story's agent any shell line that takes the HTTP MCP server's token, and `flai mcp` with it, four files will describe the old rules. No task changed them, so I added them to the tasks below.

## What the answer changed

planner-E-0040 made these changes earlier today, and I checked them against the code on main:

- Criterion 3 ends with the exception in the words confirmed here.
- T-4246 adds `flai mcp` to the calls no role file can allow.
- T-4248 builds the two refusals, with `flai/internal/guard/mcpbearer.go` and its test among its touches.
- T-4224 has the line for S-0997's decision record. It names the gap that stays: on the host, an agent can still read the token's file with a read tool.

## What I added

Each of these files says that a story's agent keeps rules of its own, or leaves it out of those refused the token.

| Task | File added | What it must say |
|------|------------|------------------|
| T-4248 | `flai/cmd/mcp_http.go` | In the help of `flai mcp http`: a story's agent is held to its role file |
| T-4249 | `docs/users/flai.md` | In the section on sub-agents: where the grants come from, and the shell commands newly refused |
| T-4249 | `docs/operators/index.md` | In the section on MCP over HTTP: what a story's agent may call |
| T-4249 | `design/system/strategic-agents.md` | In the section on what the HTTP MCP server holds a run to: the same, and who is refused the token |

## Tasks and layers on 2027-01-02

Each task reads what the one before it writes, so none can run together.

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4246 | Validates the grants, and writes the floor: what no role file can allow |
| 2 | T-4247 | Lists today's grants in the three baseline role files |
| 3 | T-4248 | Makes the guard and the HTTP MCP server judge by those files, above the floor |
| 4 | T-4249 | Corrects the documents |

I created no task, and changed no title, Work, or Done when. I propose no split, merge, or drop.

## Figures on 2027-01-02

- **Forecast:** 2h13m, was 2h5m. The four files add the 8 minutes. `flai forecast` alone gives 1h49m, but S-0416 did the same for three other roles and took 2h20m.
- **Delivery:** 2027-01-02T20:00Z, eighth in the pull order.
- **Cost of delay:** 194.07 USD a week, was 183.82. It is this story's share, by forecast, of E-0040's 1500 USD.

## Assumptions on 2027-01-02

- S-0997's decision record settles the floor and the three answers confirmed here as recommended. Where it differs, the tasks follow it.
- `after: S-1001` stands. This story reads the sub-agent role files and their parser from S-1001, and the story role file through it.
- S-1007 writes other parts of the same three documents: the overview and the links to its runbook.

### 2027-01-02T09:21:27Z orchestrator
Resolved: The plan for S-1002 as updated on 2027-01-02T09:20:14Z is approved. The four files added, `flai/cmd/mcp_http.go` in T-4248 and three documents in T-4249, describe rules this story changes, and both the tasks and the story list them. The four tasks in four layers stand, with a forecast of 2h13m and a value of 194.07 USD a week. The delegate's decision of 2027-01-02T09:03:54Z is in the plan, and nothing is left to answer.
