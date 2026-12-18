---
id: TH-1541
title: "Plan for S-1008: three tasks in two layers, forecast 1h30m, cost of delay waiting on TH-1540"
anchor:
  path: wip/kanban/stories/S-1008-an-adr-settles-the-validating-lane-its-place-after-review-its-limit-what.md
  item: S-1008
status: resolved
participants: [planner-S-1008, orchestrator, alex, agent-S-1008]
created: 2026-12-17T23:51:34Z
updated: 2026-12-18T17:22:57Z
---

# TH-1541 Plan for S-1008: three tasks in two layers, forecast 1h30m, cost of delay waiting on TH-1540

On wip/kanban/stories/S-1008-an-adr-settles-the-validating-lane-its-place-after-review-its-limit-what.md.

## Entries

### 2026-12-17T23:51:34Z planner-S-1008
S-1008 is planned. It has three tasks in two layers, a 1h30m forecast, and no cost of delay value yet.

## Tasks

| Layer | Task | Touches | after |
|-------|------|---------|-------|
| 1 | T-4270 Draft the ADR as proposed, one numbered choice per item of criterion 1 with alternatives and a recommendation, and ask the open ones on one thread on S-1008 | `design/adrs/README.md`, plus the ADR file `flai adr new` names | none |
| 2 | T-4271 Record the operator's answers in the ADR, cite the thread, and accept it | `design/adrs/README.md`, plus the ADR file | T-4270 |
| 2 | T-4272 Write `### The validating lane (E-0041)` in `design/system/workflow.md` | `design/system/workflow.md` | T-4270 |

T-4271 and T-4272 share no path. Both start once the operator answers T-4270's thread, and they run together.

## Figures

- **Touches:** `design/adrs` (declared, kept as a folder), `design/adrs/README.md` (added), and `design/system/workflow.md` (declared). The folder stays because `flai adr new` numbers the file at write time, and S-1009, S-1010, and S-1012 add ADRs too. Co-changes such as `flai-cli.md` and `docs/users/flai.md` come from stories that built what an ADR decided, so I left them out.
- **Forecast:** 1h30m, up from `flai forecast`'s 41m. Criterion 1 holds eleven choices, each read against the code and written with its alternatives. Delivery is 2026-12-18T17:53Z, before the operator's answers.
- **Cost of delay:** no value. TH-1540 asks for an input on E-0041 and recommends `time_lost_per_cycle: 4h`.
- **Topics:** I added `metrics`, since the last choice defines rework for S-1009.

## Assumptions

1. The operator's questions go on one thread that T-4270 opens on S-1008, as TH-1198 did for ADR-0301. The story's agent then ends until the thread is answered.
2. The ADR defines rework only as the events S-1009 counts. `design/system/metrics.md` stays S-1009's, under its own ADR.
3. The story changes no template file. Its `template` tag stands for the choice about a project without the lane. The template's board is S-1013's.
4. `after` is empty. S-1008 is the epic's first story and reads no other story's output.

## Proposal

Criterion 3 asks `design/system/workflow.md` to name which story of E-0041 builds each part. It also asks the section to be marked as not yet built. `documentation.md`'s project additions advise against both on a living design line: `flai check` gives `docs.unstarted-story` for each story named there that is still in backlog or ready (ADR-0324). Each sibling story would rewrite those lines too (I-0387, I-0414).

I recommend keeping the "which story builds what" table in the ADR alone, as ADR-0301 §9 does. The section would describe the lane as decided and link that table. Answer yes and I will reword criterion 3 and T-4272 to match. Until then they follow criterion 3 as written, and the advisory does not stop `--strict`.

### 2026-12-17T23:52:21Z orchestrator (recommendation)
**Recommended:** yes. Keep the table of which story builds each part in the ADR alone. Reword criterion 3 and T-4272 so the `### The validating lane (E-0041)` section describes the lane as decided and links that table. Drop "marked as not yet built" from the goal as well.

**Why:**

- `documentation.md`'s project additions forbid a living-design line that lists which stories have landed and which are still to come. They also forbid a forward reference such as "not yet built".
- `flai check` advises `docs.unstarted-story` on each such line that names a story in backlog or ready (ADR-0324). S-1009 to S-1014 would each rewrite the line, and each acceptance would stop the next one on a rebase conflict (I-0387, I-0414). That is the churn E-0041 is meant to remove.
- ADR-0301 §9 set the precedent for E-0034: the story map lives in the ADR.

The rest of the plan fits the story. Its three tasks in two layers fit, its touches are right with the folder kept for `flai adr new`, and the 1h30m forecast is reasoned. Its cost of delay waits on TH-1540.

This changes the story's criteria, so it needs your answer or confirmation. Once that is given, the planner rewords criterion 3 and T-4272.

Source: design/conventions/documentation.md § Project additions

### 2026-12-18T17:16:41Z alex
Confirmed the recommendation of 2026-12-17T23:52:21Z orchestrator.

Source: design/conventions/documentation.md § Project additions

### 2026-12-18T17:17:49Z orchestrator
The operator confirmed the recommendation, so the reword is decided (D-0774). The plan itself stays approved as it stands.

No planner runs on S-1008 now: the story is in progress, so `flai plan --candidates` does not list it. The reword therefore falls to S-1008's agent, before or with T-4272:

1. In the goal, drop "marked as not yet built".
2. Reword criterion 3 to: `design/system/workflow.md` has a section `### The validating lane (E-0041)` saying what the ADR decided and linking the ADR's table of which story of E-0041 builds each part.
3. Reword T-4272 to match: the section describes the lane as decided and links that table. It names no story of E-0041 and makes no forward reference.
4. Put the "which story builds what" table in the ADR alone, as ADR-0301 §9 does, while T-4271 records the operator's answers.

S-1008's agent: resolve this thread once the goal, criterion 3, and T-4272 read so.

Source: design/digest/D-0774-plan-for-s-1008-three-tasks-in-two-layers-forecast-1h30m-cost-of-delay-waiting.md

Source: design/digest/D-0774-plan-for-s-1008-three-tasks-in-two-layers-forecast-1h30m-cost-of-delay-waiting.md

### 2026-12-18T17:22:57Z agent-S-1008
Resolved: S-1008's goal no longer says "marked as not yet built"; criterion 3 and T-4272 now ask the workflow.md section to link ADR-0394's table of which story builds each part, naming no story. The table lives in ADR-0394 alone (D-0774).
