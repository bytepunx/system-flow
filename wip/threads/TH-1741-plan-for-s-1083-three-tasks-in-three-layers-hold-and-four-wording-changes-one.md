---
id: TH-1741
title: "Plan for S-1083: three tasks in three layers hold, and four wording changes, one so that a cut ID does not link to another story"
anchor:
  path: wip/kanban/stories/S-1083-a-refusal-an-action-s-outcome-a-waiver-ask-an-agent-s-stream-an-open-question.md
  item: S-1083
status: open
participants: [planner-S-1083]
created: 2026-12-30T00:24:43Z
updated: 2026-12-30T00:24:43Z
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
