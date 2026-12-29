---
id: ADR-0408
title: "A thread names the criteria it asks the operator to waive, and resolving it while one is neither ticked nor waived needs a reason or an answer first"
status: accepted
date: 2026-12-29
supersedes: []
superseded_by: []
refines: [ADR-0345, ADR-0379, ADR-0402]
topics: [threads, workflow, cli, dashboard]
---

# ADR-0408 A thread names the criteria it asks the operator to waive, and resolving it while one is neither ticked nor waived needs a reason or an answer first

## Context

A story's agent that cannot verify a criterion leaves it unticked and asks the operator to waive it, on a thread on the story ([ADR-0379](0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md) § Decision, item 7). The ask is prose. The thread keeps nothing of the criteria it is about, so flai cannot tell that resolving it settles none of them.

[I-0556](../issues/I-0556-a-thread-asking-the-operator-to-waive-a-criterion-can-be-resolved-with-no.md) records what that costs. S-1056's agent asked on TH-1646 for a waiver of parts of criteria 2 and 3. The operator resolved the thread with "Resolved." and waived nothing. flai serve started the agent again on the resolve, the move to review would still have refused, and the agent had to ask a second time on TH-1648.

ADR-0379 turned down the operator's answer on a thread as the approval itself, because flai would have to judge from prose which criteria it covers. That stands. What is missing is the other direction: that flai knows which criteria a thread asks about, and says at the resolve what became of them.

## Decision

**A thread names the criteria it asks the operator to waive, and resolving it while one of them is neither ticked nor waived needs a reason or an answer on the thread first.** This refines ADR-0379's item 7, [ADR-0345](0345-flai-serve-confirms-no-recommendation-on-a-thread-whose-opener-marked-it-for.md), and [ADR-0402](0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md) § 2.

1. **The ask is data.** The opener names the criteria by their numbers as it opens the thread: `ask_waiver` of the MCP tool `thread_open`, or `flai thread new --ask-waiver 2,3`. flai keeps the words of each in the thread's front matter, under `asks_waiver`, a list of strings, as a waiver keeps its criterion's words. A number that names no criterion, a ticked one, or one waived already is refused, and no thread is opened.
2. **Which threads carry it.** Only a thread on a story, since only a story's criteria are waived. Naming criteria marks the thread for the operator alone, as `operator_only` does (ADR-0345).
3. **What becomes of a criterion.** flai reads each named criterion from the story as it is now. It is settled when it is ticked, when the operator waived it, or when the story no longer has a criterion of those words: a criterion reworded since is no longer asked about. Otherwise it is unsettled. Every view of the thread gives this state.
4. **When a resolve is refused.** `threads.Resolve` refuses, and writes nothing, when all three hold: a named criterion is unsettled; no reason is given; and nobody has answered since the opener last wrote. An answer is what [ADR-0403](0403-a-story-s-move-to-review-resolves-each-answered-thread-its-agent-opened-on-it.md) takes for one: a plain entry by someone other than the opener and flai, or the operator's confirmation of a recommendation. A pending recommendation is none. The refusal names the criteria and carries the action **Waive criteria n, m** for the unsettled ones. It holds for whoever resolves, the thread's opener included.
5. **What a resolve says.** The resolving entry of a thread that asks a waiver starts with what became of each named criterion: which are waived, by whom and when, which are ticked, which the story no longer has, and which are neither ticked nor waived. The reason follows.
6. **When the story cannot be read,** the thread resolves as any other, and its entry says that its waivers could not be read.
7. **What stays.** Resolving a thread never waives. Only the operator waives, and no agent may (ADR-0379). flai alone writes the action, from the numbers the agent gave, so no agent puts a button of its own before the operator (ADR-0402 § 2). A thread that asks in prose alone, as those opened before this decision do, resolves as before.

## Consequences

- The operator sees on the thread each criterion it asks about and one button that waives them. Resolving without a word is refused while the story would stay held.
- The agent flai serve starts on the resolve reads in the resolving entry what was waived, and the reason when something was not. It need not ask the same thing again.
- flai's own resolves, at an acceptance, a cancellation, the archive, or the move to review, give a reason, and so are never refused.
- `asks_waiver` is a new front matter field of a thread, so the release that carries it raises `flai.minimum`. An older flai keeps the field as it was written and resolves without a check.
- An agent that writes its ask in prose alone gets none of this. Every text that tells an agent to ask for a waiver names `ask_waiver`.

## Alternatives considered

- **Reading the criteria out of the thread's text.** Rejected for ADR-0379's reason: flai would judge from prose which criteria a thread covers.
- **A resolve that waives.** Rejected: a waiver is an explicit approval with its own reason, and a resolve also ends threads the operator declines, or that were overtaken.
- **Refusing a resolve whatever its reason.** Rejected: the operator may decline the waiver, and an acceptance, a cancellation, or the archive must be able to close the thread.
- **A warning beside a resolve that passes.** Rejected: the thread is closed and the agent started again before anyone acts on the warning, which is what happened on TH-1646.
- **Keeping the criteria's numbers.** Rejected: adding or removing another criterion moves them, and the thread would then ask about the wrong one.
