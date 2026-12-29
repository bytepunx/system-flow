---
id: S-1083
type: story
nature: improvement
title: A refusal, an action's outcome, a waiver ask, an agent's stream, an open question, and the assistant's chat link every artifact ID they name
status: backlog
parent: E-0044
owner: agent
created: 2026-12-29T22:00:10Z
updated: 2026-12-29T23:43:13Z
transitions: []
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/Refusal.svelte.test.ts, flaiover/src/lib/components/ActionButton.svelte, flaiover/src/lib/components/ActionButton.svelte.test.ts, flaiover/src/lib/components/WaiverAsk.svelte, flaiover/src/lib/components/WaiverAsk.svelte.test.ts, flaiover/src/lib/components/ForecastEdit.svelte, flaiover/src/lib/components/ForecastEdit.svelte.test.ts, flaiover/src/lib/components/AgentStream.svelte, flaiover/src/lib/components/AgentStream.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/lib/components/OpenQuestions.svelte, flaiover/src/lib/components/OpenQuestions.svelte.test.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, flaiover/src/routes/assistant/+page.svelte, flaiover/src/routes/assistant/page.svelte.test.ts]
after: [S-1049]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
draft: true
forecast:
  duration: 45m
  delivery: 2026-12-30T13:20:00Z
  basis: "Its own forecast of 45m; 24th in the pull order with an in-progress limit of 4, behind S-1014, S-1067, S-1080, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1081 and S-1082."
  by: flai
  at: 2026-12-29T23:43:13Z
---
# S-1083 A refusal, an action's outcome, a waiver ask, an agent's stream, an open question, and the assistant's chat link every artifact ID they name

## Goal

E-0043 gave the dashboard one component for a refusal, one for an action's button and outcome, and one for a waiver ask. They draw flai's words on 22 pages and components, all as plain text. The agent's stream, a story's last log line, an open question, and the assistant's chat do the same. Each links every ID its text names, through S-1049's `LogText`.

## Acceptance criteria

- [ ] `Refusal.svelte` links the IDs in flai's message. `ActionButton.svelte` links those in its confirm question, its running and done detail, and its failure's reason. A button's label stays text.
- [ ] `WaiverAsk.svelte` links the IDs in each criterion's words, a waiver's reason, and a read error. `ForecastEdit.svelte` links the story in its saved line and the IDs in its error and findings.
- [ ] `AgentStream.svelte` links the IDs in each stream line, and each line keeps its white space. `ActivityView.svelte` links those in a story's last log line. `OpenQuestions.svelte` links those in each question.
- [ ] `AssistantChat.svelte` links the IDs in the chat's title and in the operator's own messages, whose line breaks stay. The assistant page links those in its error and its off line. A conversation's tile, which is a control of its own, stays text.
- [ ] Each changed component's test finds a link for an ID in each of these texts, and no link sits inside a button or another link.

## Tasks

- T-4640 A refusal, an action's button, a waiver ask, and the forecast form link the IDs in flai's words
- T-4641 An agent's stream, a story's last log line, and an open question link the IDs they name
- T-4642 The assistant's chat and page link the IDs in a title, the operator's messages, and an error

## Notes

Found on 2026-12-29, when planner-E-0044 planned the epic again: E-0043 and the review page's own stories (S-1064, S-1066, S-1075) landed after the inventory of 2026-12-22. `LogText` was to cover the agent's stream lines by the inventory, but `AgentStream.svelte` draws each line's text itself. The assistant's own replies are markdown, which S-1051 links.

`HostActionNotice.svelte` and `UpgradeNotice.svelte` draw the dashboard's own fixed words and name no item, so they stay as they are.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `Refusal.svelte`, `ActionButton.svelte`, `WaiverAsk.svelte`, `ForecastEdit.svelte`, and their tests | Criteria 1, 2, and 5. Layout: E-0043's components, each with flai's text in plain braces. S-1071, in progress, changes the first two on other lines. |
| `AgentStream.svelte`, `ActivityView.svelte`, `OpenQuestions.svelte`, and their tests | Criteria 3 and 5. Layout: the explorer's finds. |
| `AssistantChat.svelte`, `routes/assistant/+page.svelte`, and their tests | Criteria 4 and 5. Layout: the explorer's finds. It also settles the assistant page's conversation message that S-1048's sweep was to check. |

Not taken: the components' examples files, since no prop changes; `lib/actions.ts` and `lib/refusal.ts`, whose words stay strings; the callers of `Refusal` and `ActionButton`, which change nothing. No folder touch.

Tasks and layers: a chain of three, since all change flaiover (D-0732).

`after`: S-1049. This story reads its `LogText.svelte`, which links IDs. It draws no ID of its own, so it needs nothing of S-1048 directly.

From `flai touches suggest`, `routes/activity/+page.svelte` (35%) and `lib/activity.ts` (26%) are left out: the first only draws `ActivityView`, and the second's words stay strings.

Figures:

- Forecast 45m, `flai forecast`'s 48m rounded (124 s per unit over size 23). Nine components, each a line or a few drawn through `LogText` with a test beside it; the stream's white space is the one care. Delivery is flai's, which moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator.
