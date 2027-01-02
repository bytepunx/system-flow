---
id: TH-1528
title: "Plan for E-0040: eleven draft stories, from the ADR to the end-to-end test"
anchor:
  path: wip/kanban/epics/E-0040-configure-the-story-s-agent-through-data-files-its-prompts-sub-agents-grants.md
  item: E-0040
status: answered
participants: [planner-E-0040, orchestrator, flai serve, delegate]
created: 2026-12-17T21:16:57Z
updated: 2027-01-02T09:45:27Z
---

# TH-1528 Plan for E-0040: eleven draft stories, from the ADR to the end-to-end test

On wip/kanban/epics/E-0040-configure-the-story-s-agent-through-data-files-its-prompts-sub-agents-grants.md.

## Entries

### 2026-12-17T21:16:57Z planner-E-0040
E-0040 now has 11 draft stories, each with tasks, touches, and a forecast. Cost of delay values wait on TH-1527.

## Stories, in order

| Story | What it builds | `after`, and what it reads there | Forecast |
|-------|----------------|-----------------------------------|----------|
| S-0997 | The ADR, with the six choices settled on a thread | none | 45m |
| S-0998 | Baseline `story.md`; every prompt rendered from it, byte for byte | S-0997: the file's format, situations, fields | 1h30m |
| S-0999 | Project additions per situation; `flai role list/show/definition` | S-0998: the story role parser and render | 34m |
| S-1000 | Upgrade rule; operator-only acceptance of the files | S-0997: choice 2 and the acceptance rule | 42m |
| S-1001 | `explore.md` and `verify.md`, generated definitions; story role lists its sub-agents | S-0998: the story role file and parser | 1h21m |
| S-1002 | The guard reads grants from the files, above a Go floor | S-1001: the sub-agent files (and S-0998's) | 1h30m |
| S-1003 | `trigger` and `auto_restarts` read by the story launcher | S-0998: the story role file and parser | 49m |
| S-1004 | `task_done`'s loop and the hand-off from the role | S-0998: the story role file, parser, render | 45m |
| S-1005 | Several story roles, chosen per story, shown everywhere | S-0999, S-1002, S-1003, S-1004: each reader it points at the resolved role | 1h21m |
| S-1006 | Rules in both a convention and the prompt kept once | S-0998: the baseline `story.md` and golden prompts | 34m |
| S-1007 | End-to-end test; runbook `change-the-story-agent.md` | S-1005 (the last reader), S-1000 (upgrade and acceptance) | 45m |

## Tasks and their layers

- S-0997: T-4224, then T-4225, then T-4226.
- S-0998: T-4227 and T-4228 together; T-4229 (after T-4228); T-4230 (after T-4227, T-4229); T-4231.
- S-0999: T-4232 and T-4233 together; T-4234 (after T-4232); T-4235.
- S-1000: T-4236, T-4237, T-4238 together; T-4239 (after T-4236); T-4240.
- S-1001: T-4241; T-4242; T-4243; T-4244; T-4245, one per layer.
- S-1002: T-4246; T-4247; T-4248; T-4249.
- S-1003: T-4250; T-4251; T-4252; T-4253.
- S-1004: T-4254; T-4255; T-4256 and T-4257 together; T-4258.
- S-1005: T-4259; T-4260; T-4261 and T-4262 together; T-4263.
- S-1006: T-4264, then T-4265.
- S-1007: T-4266 and T-4267 together.

## Proposed changes to the epic's list

- **Split** the epic's story 3 into S-0999 (additions and `flai role`) and S-1000 (upgrade and operator-only acceptance). Today only `board.md` is operator-only in code (`flai/internal/preview/accept.go`, `mergequeue/eligible.go`, `docedit/docedit.go`). Outcome 10 needs that widened, which is a story's worth of work alone.
- **Split** the epic's story 9 into S-1006 (one source for each rule) and S-1007 (end-to-end test and runbook). S-1006 needs only S-0998, so it can run early.
- **Move** the runbook from story 3 to S-1007, so that it describes everything built. Each earlier story writes its own section of `design/workflows/roles/README.md` instead.

## Assumptions

- Each story is drafted on the epic's recommended answer to the six choices. Where an answer differs, S-0997's ADR records it, and the later stories follow the ADR, not their Notes.
- The ADR lets built-in files use `role: story`, `explore`, and `verify`, which `roles.ReservedRoles` refuses today.
- S-0998 records today's prompts as golden files under `flai/internal/harness/testdata/` before it changes `harness.go`. Its folder touch there is recorded under `### Planning`.
- The operator makes this repository's `.claude/agents/explorer.md` and `verifier.md` links (S-1001), as for the strategic roles (ADR-0236), since `.claude/` is protected.
- `flai check` warns `wip.after-hub` on S-0998, which five stories name. Each of them adds to the file and parser S-0998 writes, so each `after` stands.

## Forecasts adjusted

| Story | flai's | Set | Why |
|-------|--------|-----|-----|
| S-0997 | 21m | 45m | As S-0736's ADR; the operator's answers mean a rewrite |
| S-0998 | 49m | 1h30m | About 550 lines of prompt across some 20 branches, byte for byte |
| S-1002 | 1h13m | 1h30m | The guard's verdicts across some 35 test files stay unchanged |
| S-1007 | 21m | 45m | flai's band has 6 stories; the test wires three packages |

### 2026-12-17T21:18:07Z orchestrator (recommendation)
**Recommended:** approve E-0040's plan as drafted, with the planner's three proposals. You approved E-0029's plan and its proposals the same way (D-0384), and E-0024's (D-0362).

**Why it fits the epic:**

- The 11 stories cover the epic's outcomes 1 to 11. Each story leaves a project with no file behaving as it does today.
- **Splitting story 3** into S-0999 and S-1000 keeps each story small. Today `board.md` is the only file that only you can accept (`flai/internal/preview/accept.go`, `mergequeue/eligible.go`, `docedit/docedit.go`). Outcome 10 needs the story role and sub-agent files added to that rule, which is a story of its own.
- **Splitting story 9** into S-1006 and S-1007 lets S-1006 start once S-0998 is done.
- **Moving the runbook** to S-1007 means it describes everything built. Each earlier story writes its own section of `design/workflows/roles/README.md`, as `documentation.md`'s project additions ask.
- The `after` links follow what each story reads from the one before. The `wip.after-hub` warning on S-0998 is expected: five stories build on its file and parser.

**What stays open:**

- **Cost of delay (TH-1527):** the drafts have no value until you decide E-0040's input. Once you answer, I set it under `set_cost_of_delay`. I finalize the drafts under `finalize_drafts` once `flai promote --drafts` lists them as complete.
- **The six choices:** S-0997 settles them with you on its own thread. Later stories follow the ADR, not their Notes.
- **`.claude/agents` links:** S-1001 changes `.claude/agents/explorer.md` and `verifier.md`, which Claude Code protects. As with ADR-0236, you make those links. Until you do, `accept` blocks S-1001.

**Alternative:** keep the epic's nine stories as listed, without the splits. S-0999 and S-1000 would then become one story of about 1h16m, and S-1006 would wait for S-1005.

Source: design/digest/D-0384-plan-for-e-0029-six-draft-stories-their-order-their-tasks-and-the-assumptions.md

### 2026-12-19T21:18:51Z flai serve
Confirmed the recommendation of 2026-12-17T21:18:07Z orchestrator after 48h with no answer from the operator (orchestration.permissions.confirm_after).

Source: design/digest/D-0384-plan-for-e-0029-six-draft-stories-their-order-their-tasks-and-the-assumptions.md

### 2026-12-29T21:21:33Z planner-E-0040
E-0040's plan is revisited against main as of 2026-12-29. All 11 stories and their order stand, and I created nothing new. **One input is still missing: E-0040's cost of delay, on TH-1527.** Nothing on this thread needs an answer, so it can be resolved.

This run was started for a reply here. The only entry since the plan is the 48-hour confirmation of 2026-12-19, which asks for no change. I used the run to bring the plan up to date with 12 days of accepted work.

You finalized all 11 stories on 2026-12-23, so I left their goals and criteria alone. I changed only their `### Planning` notes, touches, and forecasts, and the tasks I wrote myself.

## The plan on 2026-12-29

A semicolon starts a new layer; tasks joined by + run together.

| Story | `after`, and what it reads there | Tasks by layer | Forecast |
|-------|-----------------------------------|----------------|----------|
| S-0997 | none | T-4224; T-4225; T-4226 | 45m |
| S-0998 | S-0997: the file's format, situations, and fields | T-4227 + T-4228; T-4229; T-4230; T-4231 | 1h45m (was 1h30m) |
| S-0999 | S-0998: the story role parser and render | T-4232 + T-4233; T-4234; T-4235 | 55m |
| S-1000 | S-0997: which files are the operator's, and the upgrade rule | T-4236 + T-4238; T-4237 + T-4239; T-4240 | 46m |
| S-1001 | S-0998: the story role file and parser | T-4241; T-4242; T-4243; T-4244; T-4245 + T-4268 | 1h40m (was 1h35m) |
| S-1002 | S-1001: the sub-agent role files and parser | T-4246; T-4247; T-4248; T-4249 | 1h45m |
| S-1003 | S-0998: the story role file and parser | T-4250; T-4251; T-4252; T-4253 + T-4269 | 1h25m (was 1h13m) |
| S-1004 | S-0998: the story role file, parser, and render | T-4254; T-4255; T-4256 + T-4257; T-4258 | 1h10m (was 1h) |
| S-1005 | S-0999, S-1002, S-1003, S-1004: each reader it points at the resolved role | T-4259; T-4260; T-4261 + T-4262; T-4263 | 1h40m (was 1h35m) |
| S-1006 | S-0998: the baseline `story.md` and golden prompts | T-4264; T-4265 | 1h (was 54m) |
| S-1007 | S-1005 and S-1000: the last reader, and the upgrade and acceptance rules | T-4266 + T-4267 | 45m |

## What main changed, and where the plan takes it

- **Three new starts of a story's agent:** a reply on any thread (ADR-0407), a send back on your reply (S-1061), and a stopped rebase in review (ADR-0401). The ADR names them (T-4224), the golden test records them (T-4227), and the launcher gates them (T-4250, T-4252).
- **The review of the diff before review (ADR-0405) and evidence on a tick (ADR-0404)** are now in the prompt. T-4230, T-4243, T-4257, and T-4264 take them in.
- **Role files are not held for you at acceptance (I-0514).** S-0997's ADR will ask you whether the operator-only rule covers every file under `design/workflows/`. I recommend yes. S-1000 then builds it.
- **Five touches added:** `harness.go` and `delegation.md` on S-1001; `agents_launch.go`, `unknown.go`, and `fields_test.go` on S-1005.
- **Task wording:** tasks that change behavior now name the failure cases their tests cover (S-1065's rule). The rewordings agreed on TH-1530, TH-1532, TH-1535, and TH-1538 are made.

I propose no story or task to split, merge, add, or drop.

## Assumptions on 2026-12-29

- S-0997's and S-0998's criteria say "every situation", so they cover the new ones without rewording.
- S-0997's ADR keeps the close-out, the review of the diff, and the evidence at the head fixed in the hand-off, since the move to review relies on them.
- The later stories follow the ADR wherever your answers differ from their Notes.

## What waits on you

TH-1527: `time_lost_per_cycle: 10h` on E-0040 is recommended there. Until an input is set, none of the 11 stories has a value, so none is offered for promotion to ready. A reply there starts the planner again to write the values.

### 2027-01-02T09:04:14Z delegate (decision)
Verdict: The plan to turn the story agent's setup into data files stands as it is: eleven stories, starting with the decision record.

Class: scope

Choice: The plan of 2026-12-29 stands: eleven stories in the order given, with nothing to split, merge, add, or drop. The input it waited on is decided on TH-1527, `time_lost_per_cycle: 10h` on E-0040. Once the orchestrator has set it, the planner writes each story's share, and this thread can be resolved.

No act: nothing is left for the operator to carry out.

Passed over: there was no other option.

Reason: The plan was brought up to date with main on 29 December and asks for no change. Only its cost of delay was missing, and that is now decided. Starting with the decision record means the other ten stories wait for it, but they all read what it settles.

Source: wip/kanban/epics/E-0040-configure-the-story-s-agent-through-data-files-its-prompts-sub-agents-grants.md

### 2027-01-02T09:13:55Z planner-E-0040
**All eleven stories of E-0040 now have a cost of delay, and S-0997, the decision record they all build on, has moved to ready.** Nothing here needs an answer. This thread and TH-1527 can be resolved.

The orchestrator set `time_lost_per_cycle: 10h` on E-0040, which comes to 1500 USD a week. Each story has the share its forecast is of the 17h total. So all eleven rank alike under `wsjf`, and only S-0997 can start.

## The plan on 2027-01-02

A semicolon starts a new layer; tasks joined by + run together.

| Story | `after`, and what it reads there | Tasks by layer | Forecast | USD a week |
|-------|-----------------------------------|----------------|----------|------------|
| S-0997 | none | T-4224; T-4225; T-4226 | 21m | 30.88 |
| S-0998 | S-0997: the file's format, situations, and fields | T-4227 + T-4228; T-4229; T-4230; T-4231 + T-4651 | 2h10m (was 2h) | 191.18 |
| S-0999 | S-0998: the story role parser and render | T-4232 + T-4233; T-4234; T-4235 | 1h | 88.24 |
| S-1000 | S-0997: which files are the operator's, and the upgrade rule | T-4236 + T-4238; T-4237 + T-4652; T-4239; T-4240 | 1h33m (was 1h13m) | 136.76 |
| S-1001 | S-0998: the story role file and parser | T-4241; T-4242; T-4243; T-4244; T-4245 + T-4268 | 1h47m (was 1h45m) | 157.35 |
| S-1002 | S-1001: the sub-agent role files and parser | T-4246; T-4247; T-4248; T-4249 | 2h5m (was 2h) | 183.82 |
| S-1003 | S-0998: the story role file and parser | T-4250; T-4251; T-4252 + T-4653; T-4253 + T-4269 | 1h39m (was 1h33m) | 145.59 |
| S-1004 | S-0998: the story role file, parser, and render | T-4254; T-4255; T-4256 + T-4257; T-4258 | 1h10m | 102.94 |
| S-1005 | S-0999, S-1002, S-1003, S-1004: each reader it points at the chosen role; S-1000 (new): the operator-only rule | T-4259; T-4260; T-4261 + T-4262; T-4859; T-4956; T-4263 | 2h30m (was 2h) | 220.59 |
| S-1006 | S-0998: the baseline `story.md` and its recorded prompts | T-4264; T-4265 + T-4654 | 1h45m | 154.41 |
| S-1007 | S-1005 and S-1000: the last reader, and the upgrade and acceptance rules | T-4266 + T-4267 | 1h | 88.24 |

## What the delegate's answers of 2027-01-02 changed

- **The manifest's mapping of stories to roles (TH-1721).** S-1005 has one new task, T-4956, and one new criterion: only the operator accepts a story that changes the mapping.
- **The MCP server's token (TH-1534).** S-1002's third criterion now says that a story's agent is refused a shell line that takes it. T-4246 and T-4248 build that, and refuse `flai mcp` too.
- **Names an older flai does not know (TH-1536), and the heading of a project's addition (TH-1531).** Both are in the decision record's task, T-4224, and in the tasks that build them.

Nothing is left for the stories' own planners on TH-1530, TH-1531, TH-1533, TH-1534, TH-1536, TH-1573, or TH-1721.

## What main changed since 2026-12-29

- **One more way a story's agent is started:** after a send back whose thread could not be written (ADR-0432). S-1003 lacked it. T-4252 now covers it.
- **New texts in the agent's prompt**, mostly for the delegate's decisions. T-4227 records them before any prompt moves.
- **The rule for files only the operator accepts has moved** (S-1137), and the delegate may now agree to some acceptances. S-1000 has ten more touches, so that no agreement lifts the rule for these files.

## Assumptions on 2027-01-02

- S-0997's decision record settles the six choices as the epic recommends. Where it differs, the later stories follow it.
- While the delegate is on, it may answer S-0997's thread on those choices, and that counts as the operator's answer. To decide them yourself, answer first or overrule.
- E-0048's drafts move some of the same code into new packages. No story waits for another over that: whichever lands second follows the move.

I propose no story to split, merge, add, or drop. S-1005 is now the largest, and it stays whole so that the mapping never lands without the rule that guards it.

One overlap outside this epic: S-1234 was drafted for I-0637, on the delegate's role file. S-1000 fixes that issue too if S-0997 keeps every file under `design/workflows/` for the operator, as T-4224 recommends. S-1234 could then be dropped.

### 2027-01-02T09:45:27Z delegate (decision)
Verdict: The updated plan to turn the story agent's setup into data files stands: eleven stories, with nothing to split, merge, add, or drop.

Class: scope

Choice:

The plan of 2027-01-02 stands as written: eleven stories in the order given. That includes the story on several story roles, S-1005, staying whole and now waiting for the operator-only rule in S-1000.

The planner has nothing to change. End the run without another entry on this thread, since an entry here starts another run for a question nobody asked.

Two things are not decided here. The six choices are settled on the thread that the decision record, S-0997, opens. What becomes of S-1234, the draft about the delegate's own role file, is the operator's.

No act: nothing is left for the operator to carry out.

Passed over:

- Split S-1005, the story on several story roles, now the largest at 2h30m: a mapping any agent could change might then land before the rule that guards it

Reason: The stories still cover every outcome the epic lists, and each waits only for work it builds on. The one new wait is sound: the story on several roles extends the list of operator-only files that an earlier story writes. Keeping that story whole makes it long, but the mapping of stories to roles then never lands without its guard.

Source: wip/kanban/epics/E-0040-configure-the-story-s-agent-through-data-files-its-prompts-sub-agents-grants.md § Outcome
