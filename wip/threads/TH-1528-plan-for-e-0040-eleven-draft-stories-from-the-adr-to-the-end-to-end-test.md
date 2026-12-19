---
id: TH-1528
title: "Plan for E-0040: eleven draft stories, from the ADR to the end-to-end test"
anchor:
  path: wip/kanban/epics/E-0040-configure-the-story-s-agent-through-data-files-its-prompts-sub-agents-grants.md
  item: E-0040
status: answered
participants: [planner-E-0040, orchestrator, flai serve]
created: 2026-12-17T21:16:57Z
updated: 2026-12-19T21:18:51Z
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
