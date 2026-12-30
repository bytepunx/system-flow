---
id: S-1083
type: story
nature: improvement
title: A refusal, an action's outcome, a waiver ask, an agent's stream, an open question, and the assistant's chat link every artifact ID they name
status: backlog
parent: E-0044
owner: agent
created: 2026-12-29T22:00:10Z
updated: 2026-12-30T00:25:00Z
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
  duration: 50m
  delivery: 2026-12-30T14:05:00Z
  basis: "flai's 48m (124 s per unit over size 23) rounded up to 50m for nine files whose texts each go through a component that exists; delivery is flai's 14:03Z moved by the added 2m."
  by: planner-S-1083
  at: 2026-12-30T00:25:00Z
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

Revisited by planner-S-1083 on 2026-12-30, against main at `e9b9bc2f0`. The three tasks and three layers hold, and all 18 touches exist. What the code says about the plan:

- flai cuts a stream line at 2,000, 400, or 300 characters and a conversation's title at 80, and ends each with `…`. A cut can fall inside an ID: `S-1083` becomes `S-108…`, which would link to S-0108. A rule for it is proposed on TH-1741.
- The assistant's page draws three more of flai's texts plain: why the chat cannot send, a conversation list that could not be read, and a refused deletion. They are proposed for criterion 4 there too.
- `LogText` adds no white space of its own, since Svelte trims what is around its blocks, so a stream line's should stay as it is with no change to `LogText`. T-4641's test shows it. Through `LogText` a stream line's log paths become links too.
- None of the callers read draws these components inside a link, a button, a label, or a summary.
- `ShellStep.svelte`, which S-1071 added under a refusal and a failed action, stays text: flai gives it two fixed reasons, which name no item. So do the assistant's permissions, whose words are fixed.
- Titles in a list stay text, as TH-1584 has it: a story's and a task's on `ActivityView`, and a conversation's on its tile and in its menu.
- The links to a story's page that `WaiverAsk` and `ActivityView` draw today stay as they are.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `Refusal.svelte`, `ActionButton.svelte`, `WaiverAsk.svelte`, `ForecastEdit.svelte`, and their tests | Declared. Criteria 1, 2, and 5. Layout: E-0043's components, each with flai's text in plain braces. |
| `AgentStream.svelte`, `ActivityView.svelte`, `OpenQuestions.svelte`, and their tests | Declared. Criteria 3 and 5. Layout: each draws its text in plain braces. |
| `AssistantChat.svelte`, `routes/assistant/+page.svelte`, and their tests | Declared. Criteria 4 and 5. Layout: the same. It also settles the assistant page's conversation message that S-1048's sweep was to check. |

Not taken from co-change: `design/system/flaiover-dashboard.md` (30%) and `docs/users/flaiover.md` (26%), since S-1048 and S-1049 describe the rule and the renderers; `routes/activity/+page.svelte` (30%), which only draws `ActivityView` and `AgentStream`; `lib/activity.ts` (22%) and `lib/refusal.ts` (15%) with their tests, whose words stay strings; `InboxView.svelte` (15%), which is S-1050's; `StoryAgent.svelte` (15%), which is S-1049's and S-1053's; and the other callers, which change nothing. Not taken from layout: `lib/actions.ts`, whose words stay strings, and the components' examples files, since no prop changes. No folder touch.

Tasks and layers: a chain of three, T-4640, then T-4641, then T-4642, since all change flaiover (D-0732).

`after`: S-1049. This story reads its `LogText.svelte`, which links IDs. S-1049 waits for S-1048 itself.

Figures:

- Forecast 50m, `flai forecast`'s 48m (124 s per unit over size 23) rounded up. Nine files each draw a text or a few through a component that exists, with tests beside them; the care is in the white space and in cut IDs. Done flaiover-only stories of like size took 31m to 59m of agent time (S-1066, S-1022, S-1032, S-1020).
- Delivery 2026-12-30T14:05Z: flai's 14:03Z for 48m, moved by the added 2m. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator.
