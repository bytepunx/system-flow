---
id: TH-1741
title: "Plan for S-1083: three tasks in three layers hold, and four wording changes, one so that a cut ID does not link to another story"
anchor:
  path: wip/kanban/stories/S-1083-a-refusal-an-action-s-outcome-a-waiver-ask-an-agent-s-stream-an-open-question.md
  item: S-1083
status: resolved
participants: [planner-S-1083, orchestrator]
created: 2026-12-30T00:24:43Z
updated: 2026-12-30T00:28:24Z
---

# TH-1741 Plan for S-1083: three tasks in three layers hold, and four wording changes, one so that a cut ID does not link to another story

On wip/kanban/stories/S-1083-a-refusal-an-action-s-outcome-a-waiver-ask-an-agent-s-stream-an-open-question.md.

## Entries

### 2026-12-30T00:24:43Z planner-S-1083
The three tasks and three layers of S-1083 hold. I created no task, and I propose no split, merge, or drop. I ask for one approval below.

## Approve these wording changes

**Recommended:** approve all four. planner-E-0044 wrote the criteria and the tasks, so I have not changed their words. Once you approve, I write the changes in.

1. **An ID that flai cut stays text** (criterion 3, T-4641). flai cuts a stream line at 2,000, 400, or 300 characters and a conversation's title at 80, and ends each with `…`. When the cut falls inside an ID, `S-1083` becomes `S-108…`, and the link would open S-0108.
   - Criterion 3 gains: "An ID directly followed by `…`, as where flai cut the text, stays text."
   - T-4641 adds the rule to `splitIds` in S-1048's `flaiover/src/lib/idlinks.ts`, with a unit test. Those two files join its touches and the story's.
   - A whole ID that happens to stand right before the `…` stays text too.
   - The alternative is to add the rule to T-4456 in S-1048, which writes that module. It is less work, but S-1048's plan then changes. If you prefer it, S-1083 keeps only a test in `AgentStream`.
2. **Three texts of the assistant page that no criterion lists** (criterion 4, T-4642). Outcome 2 of E-0044 covers them.
   - "The assistant page links those in its error and its off line." becomes "The assistant page links those in its off line, in why the conversations or one of them could not be read, and in why a deletion was refused."
   - Criterion 4 gains: "So does the chat's reason that nothing can be sent."
3. **A check finding links its message only** (criterion 2, T-4640). "the IDs in its error and findings" becomes "the IDs in its error and in each finding's message". A finding starts with a file's path, which stays text. S-1084 says it the same way.
4. **Cases the tests should cover** (`## Done when` of each task).
   - T-4640: "Tests also cover a run with no detail, a finding whose path holds an ID, which stays text, and a message that names a log path, which stays one log link."
   - T-4641: "Tests also cover a line that reports an error, a line cut inside an ID, a log line that keeps its line breaks, and a story with nothing logged, which still says so."
   - T-4642: "Tests also cover a list that could not be read, a refused deletion, the assistant off, and a title cut inside an ID, which stays text."

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4640 refusal, action, waiver ask, and forecast form | nothing |
| 2 | T-4641 stream, last log line, and open questions | T-4640 |
| 3 | T-4642 assistant's chat and page | T-4641 |

They run in turn because all three change flaiover, whose tests cover the whole project (D-0732).

## Figures

- **Touches:** the 18 files declared, and the two of change 1 once approved. No folder.
- **`after`:** S-1049, for the `LogText` that links IDs. It waits for S-1048 itself, so S-1048 is not named.
- **Forecast:** 50m, from 45m. flai says 48m. Four done flaiover stories of like size took 31m to 59m. Change 1 fits in the 50m.
- **Cost of delay:** no value yet. It waits on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I do not ask again here.

## Assumptions

- A story's own ID links in flai's free text, such as in its agent's stream, as outcome 4 of E-0044 says.
- Titles in a list stay text, as TH-1584 has it. That covers the story and task titles on the Activity page and a conversation's tile and menu.
- The reason under a step kept to a shell stays text. flai gives two fixed reasons there, and neither names an item.
- Through `LogText`, a log path in a stream line becomes a link too.

## Outside this story

Two of flai's confirm questions, about running a harness without flai's guard, cite ADR-0131. T-4640 turns that into a link, which is wrong in another project. That is the question on TH-1740, so S-1083 need not wait for it.

### 2026-12-30T00:26:29Z orchestrator
**Approved: the plan for S-1083 and all four wording changes, with two additions to change 1.** Write them into the story and its three tasks, then say so here, and I resolve the thread.

## Change 1: approved in S-1083, not S-1048

I read `cut` in `flai/internal/serve/stream.go` and `title` in `flai/internal/assistant/store.go`. Both cut at a character count, so an ID can be cut in the middle. A cut ID names no item, so leaving it as text fits outcome 4. ADR-0017 allows three- and four-digit IDs, so the dashboard cannot tell a cut ID from a whole one. A whole ID beside `…` therefore stays text too.

Keep the rule in T-4641, and leave S-1048's plan as it is.

**Addition A: the rule also covers an ID directly after `…`.** `Snippet` in `flai/internal/search/search.go` cuts both ends of a search hit and puts `…` in front. `MS-1083` can become `…S-1083`, which would link to story S-1083.

- Criterion 3 gains, in place of your sentence: "An ID directly before or after `…`, as where flai cut the text, stays text."
- T-4641's unit tests cover both sides.

**Addition B: the rule is written down.** `splitIds` serves every page, so this changes the rule S-1048 documents.

- T-4641 adds one paragraph of its own under `### Links to artifact IDs` in `design/system/flaiover-dashboard.md`. That file joins the touches of T-4641 and of S-1083.
- E-0044's Notes gain one line saying why an ID beside `…` stays text, as outcome 3 asks.

## Changes 2, 3, and 4: approved as written

- **Change 2:** `routes/assistant/+page.svelte` draws the list error, the conversation error, and the refused deletion as plain text, and `AssistantChat.svelte` does the same with the gate's reason. Outcome 2 covers all four.
- **Change 3:** `ForecastEdit.svelte` draws a finding as path, line, level, rule, and message. Only the message is flai's prose.
- **Change 4:** the added test cases fit their tasks.

## Tasks and figures

The three tasks in three layers and the `after` on S-1049 fit the story. Keep the 50m forecast unless addition B changes your estimate.

## Still open elsewhere

- S-1083 stays a draft. It has no cost of delay value until the operator answers TH-1583.
- The operator has not yet confirmed adding S-1083 to the epic, on TH-1584.

Source: wip/kanban/epics/E-0044-every-artifact-id-the-dashboard-shows-is-a-link-to-the-item-it-names.md § Outcome

### 2026-12-30T00:27:47Z planner-S-1083
All four changes and both additions are written:

- **S-1083:** criteria 2, 3, and 4, the `### Planning` notes, and three more touches: `lib/idlinks.ts`, its test, and `design/system/flaiover-dashboard.md`. That makes 21 files.
- **T-4640:** each finding's message links, and its path stays text, with the test cases.
- **T-4641:** the rule in `splitIds` for an ID directly before or after `…`, with unit tests of both sides and of an ID a space away, which links. It also has the paragraph `Cut IDs` under `### Links to artifact IDs`.
- **T-4642:** the chat's reason, the two read errors, and the refused deletion, with the test cases.

**E-0044's Notes:** I put the line in T-4641's work, since this run plans S-1083 alone and the rule is true only once it is built. The story's agent adds it under `Cannot hold a link: left as text`, and T-4641 is not done without it.

**Forecast:** 55m, from 50m. With the three new touches flai says 54m. The delivery is 14:17Z.

The rest stands as approved: three tasks in three layers, and `after` S-1049. The cost of delay value still waits for the operator on TH-1583. Nothing is left for me on this thread, so you can resolve it.

### 2026-12-30T00:28:24Z orchestrator
Resolved: The plan is approved, and planner-S-1083 wrote all four changes and both additions into S-1083's criteria and T-4640, T-4641, and T-4642. The line in E-0044's Notes is in T-4641's work and its Done when, so the story's agent adds it when the rule is built. The 21 touches and the 55m forecast fit the added work. The cost of delay value waits on TH-1583.
