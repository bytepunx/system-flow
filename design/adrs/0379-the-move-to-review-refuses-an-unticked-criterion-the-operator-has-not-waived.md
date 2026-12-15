---
id: ADR-0379
title: The move to review refuses an unticked criterion the operator has not waived
status: accepted
date: 2026-12-15
supersedes: [ADR-0089]
superseded_by: []
topics: [all]
---

# ADR-0379 The move to review refuses an unticked criterion the operator has not waived

## Context

A story's acceptance criteria are checkboxes under its `## Acceptance criteria` heading. [ADR-0089](0089-acceptance-criteria-are-ticked-through-flai-by-number-by-the-story-s-agent-once.md) had the story's agent tick each through flai once verified. Its item 4 let the move to review warn of an unticked criterion and go on, since one that cannot be verified in the agent's environment stays unticked with the reason in the story's notes. It declined a refusal, because a refusal alone would force a tick on a criterion nobody verified.

Stories kept reaching review with unticked criteria (S-0969). The agent reads the warning after the move is made, and the reason in the notes is the agent's own word. The operator asked that no story reach review with an unticked criterion unless they approved it explicitly. What ADR-0089 lacked was a way to record that approval, so that a refusal need not force a tick.

## Decision

**The move to review refuses an unticked criterion the operator has not waived.** This supersedes ADR-0089. Items 1 and 2 keep its items 1 to 3; the rest reverses its item 4.

1. **Ticking is unchanged.** `flai criteria tick|untick <id> <n>...`, the MCP tool `criteria_tick`, and the host action `item.criteria` change the boxes named and no other byte of the item, as an edit of its body with `flai edit`'s checks, hash guard, and notice. A criterion is named by its number, from 1, in the order of the boxes under `## Acceptance criteria`, nested ones included, as `flai criteria list` prints them.
2. **Who ticks is unchanged.** The story's agent ticks a criterion once it has verified it. A task sub-agent or a verifier names the criteria met and does not tick. The guard refuses every sub-agent, the planner, and the orchestrator the tick, and lets them list.
3. **A waiver** is the operator's explicit approval that a story goes to review with one criterion unticked. It is an entry of the story's front matter key `waivers`: `criterion`, the words after the box; `reason`, one line; `by`; and `at`.
   - It names the criterion by its words, not its number, so adding or removing another criterion does not move it. Rewording the criterion ends the waiver: the operator approved the words they read.
   - It lives in front matter, not as a mark on the criterion's line. `flai edit`, the MCP tool `item_edit`, and a hand edit of the body all write that line, and agents use all three. None of them writes `waivers`.
   - It holds until the operator removes it, through a send-back too. On a ticked criterion it does nothing.
4. **Only the operator waives**, with `flai criteria waive <story> <n>... --reason "<why>"` in their own shell, or the dashboard's host action `item.criteria`. `flai criteria unwaive <story> <n>...` removes a waiver. No MCP tool waives. `flai guard` refuses both commands to every sub-agent and every session `flai serve` started, the orchestrator included. The commands refuse such a session themselves too, for a harness that has no guard hook.
5. **The move to review refuses** a story with an unticked criterion that is not waived, whoever moves it, the operator included, so every unticked criterion at review has a recorded reason. The baseline's, this repository's, and the template's workflow files name `criteria-ticked` there at its default severity, `refuse`. The refusal names the criteria by number and says to tick each one verified, or to ask the operator to waive it.
6. **The move to done still refuses** every unticked criterion, waived or not. A waiver lets a story into review, where the operator verifies the criterion and ticks it. In a workflow file, `criteria-ticked` passes over a waived criterion on every transition but one into a state of the `accepted` kind. The merge queue and the orchestrator's acceptance need every criterion ticked, as before.
7. **What the story's agent does** with a criterion it cannot verify: it leaves it unticked, says why in the story's notes, and asks on a thread on the story opened `operator_only`, naming each criterion and why. Then it ends, as for any question, and moves the story once the criterion is waived. `operator_only` keeps `flai serve` from confirming an orchestrator's recommendation in the operator's place ([ADR-0345](0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md)).
8. **A project may keep the warning.** A workflow file that gives `{rule: criteria-ticked, severity: warn}` on the move to review warns of the criteria neither ticked nor waived, in ADR-0089's words, and lets the move through.

## Consequences

- A story in review has every criterion ticked by its agent or waived by the operator, with who, when, and why on the item.
- A story with a criterion only the operator can verify waits in progress for their waiver, and holds its place in the in-progress limit until then.
- A project with its own workflow file keeps the severity that file gives: `flai upgrade` never writes it ([ADR-0307](0307-flai-reads-the-workflow-file-of-the-checkout-it-opens-refuses-to-open-a.md)). A file copied from an earlier baseline says `warn`, and the operator drops it there.
- `waivers` is a new front matter field, so the release that carries it raises `flai.minimum`. An older flai keeps the field as it was written and does not read it.
- An agent that hand-writes `waivers` into an item's file is not stopped. The conventions forbid it, and the entry's `by` and the file's history show it.

## Alternatives considered

- **A mark on the criterion's line**, such as `- [~]`. Rejected: the line is the body's, which agents write, and every reader of the boxes would have to learn a third mark.
- **The operator's answer on a thread as the approval.** Rejected: flai would have to judge from prose which criteria it covers.
- **Let the operator's own move pass without a waiver.** Rejected on TH-1486: the reason would go unrecorded, and the request said never.
- **A waiver that ticks, or that also passes done.** Rejected: a tick means the criterion was verified, and acceptance rests on that.
- **An MCP tool that waives.** Rejected: every agent connects over MCP, and the operator does not.
