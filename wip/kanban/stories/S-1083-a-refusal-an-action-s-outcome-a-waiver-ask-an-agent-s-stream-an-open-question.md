---
id: S-1083
type: story
nature: improvement
title: A refusal, an action's outcome, a waiver ask, an agent's stream, an open question, and the assistant's chat link every artifact ID they name
status: in-progress
parent: E-0044
owner: agent
created: 2026-12-29T22:00:10Z
updated: 2026-12-30T11:01:09Z
transitions:
  - to: ready
    at: 2026-12-30T10:11:40Z
    by: alex
  - to: in-progress
    at: 2026-12-30T11:01:09Z
    by: agent-S-1083
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/Refusal.svelte.test.ts, flaiover/src/lib/components/ActionButton.svelte, flaiover/src/lib/components/ActionButton.svelte.test.ts, flaiover/src/lib/components/WaiverAsk.svelte, flaiover/src/lib/components/WaiverAsk.svelte.test.ts, flaiover/src/lib/components/ForecastEdit.svelte, flaiover/src/lib/components/ForecastEdit.svelte.test.ts, flaiover/src/lib/components/AgentStream.svelte, flaiover/src/lib/components/AgentStream.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/lib/components/OpenQuestions.svelte, flaiover/src/lib/components/OpenQuestions.svelte.test.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, flaiover/src/routes/assistant/+page.svelte, flaiover/src/routes/assistant/page.svelte.test.ts, flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts, design/system/flaiover-dashboard.md]
after: [S-1049]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 361
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-30
      test_runs: 1
      hand_edits: 1
      work: 13
  models:
    - model: claude-opus-5-6
      input: 34
      output: 131
      cache_read: 3518307
      cache_write: 335393
      cost: 3.0019
  strategic:
    - kind: planner
      seconds: 433
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 58
          output: 40353
          cache_read: 7546840
          cache_write: 570884
          cost: 6.8838
    - kind: orchestrator
      seconds: 203
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 35
          output: 201
          cache_read: 1894782
          cache_write: 257231
          cost: 2.6885
        - model: claude-sonnet-5-6
          input: 5
          output: 28
          cache_read: 135720
          cache_write: 29380
          cost: 0.0861
forecast:
  duration: 1h10m
  delivery: 2026-12-30T13:05:00Z
  basis: "Its own forecast of 1h10m; 3rd in the pull order with an in-progress limit of 4, behind S-1052, S-1053, S-1054, S-1082, S-0241 and S-1014."
  by: flai
  at: 2026-12-30T10:40:37Z
finalized:
  by: alex
  at: 2026-12-30T06:08:01Z
---
# S-1083 A refusal, an action's outcome, a waiver ask, an agent's stream, an open question, and the assistant's chat link every artifact ID they name

## Goal

E-0043 gave the dashboard one component for a refusal, one for an action's button and outcome, and one for a waiver ask. They draw flai's words on 22 pages and components, all as plain text. The agent's stream, a story's last log line, an open question, and the assistant's chat do the same. Each links every ID its text names, through S-1049's `LogText`.

## Acceptance criteria

- [ ] `Refusal.svelte` links the IDs in flai's message. `ActionButton.svelte` links those in its confirm question, its running and done detail, and its failure's reason. A button's label stays text.
- [ ] `WaiverAsk.svelte` links the IDs in each criterion's words, a waiver's reason, and a read error. `ForecastEdit.svelte` links the story in its saved line and the IDs in its error and in each finding's message.
- [ ] `AgentStream.svelte` links the IDs in each stream line, and each line keeps its white space. `ActivityView.svelte` links those in a story's last log line. `OpenQuestions.svelte` links those in each question. An ID directly before or after `…`, as where flai cut the text, stays text.
- [ ] `AssistantChat.svelte` links the IDs in the chat's title and in the operator's own messages, whose line breaks stay. So does the chat's reason that nothing can be sent. The assistant page links those in its off line, in why the conversations or one of them could not be read, and in why a deletion was refused. A conversation's tile, which is a control of its own, stays text.
- [ ] Each changed component's test finds a link for an ID in each of these texts, and no link sits inside a button or another link.

## Tasks

- T-4640 A refusal, an action's button, a waiver ask, and the forecast form link the IDs in flai's words
- T-4641 An agent's stream, a story's last log line, and an open question link the IDs they name
- T-4642 The assistant's chat and page link the IDs in a title, the operator's messages, and an error

## Notes

Found on 2026-12-29, when planner-E-0044 planned the epic again: E-0043 and the review page's own stories (S-1064, S-1066, S-1075) landed after the inventory of 2026-12-22. `LogText` was to cover the agent's stream lines by the inventory, but `AgentStream.svelte` draws each line's text itself. The assistant's own replies are markdown, which S-1051 links.

`HostActionNotice.svelte` and `UpgradeNotice.svelte` draw the dashboard's own fixed words and name no item, so they stay as they are.

### Planning

Revisited by planner-S-1083 on 2026-12-30, against main at `e9b9bc2f0`, and again at `2611e95fd`. Between the two, none of the story's nine components and pages or their tests changed. The three tasks and three layers hold. What the code says about the plan, with the changes to the criteria and the tasks approved on TH-1741:

- flai cuts a stream line at 2,000, 400, or 300 characters and a conversation's title at 80, and ends each with `…`. A search snippet is cut at both ends. A cut can fall inside an ID: `S-1083` becomes `S-108…`, which would link to S-0108, and `MS-1083` becomes `…S-1083`. Criterion 3 and T-4641 leave an ID beside `…` as text, in S-1048's `splitIds`, so every page follows it.
- The assistant's page draws three more of flai's texts plain: why the chat cannot send, a conversation list that could not be read, and a refused deletion. Criterion 4 and T-4642 now list them.
- `LogText` adds no white space of its own, since Svelte trims what is around its blocks, so a stream line's should stay as it is with no change to `LogText`. T-4641's test shows it. Through `LogText` a stream line's log paths become links too.
- None of the callers read draws these components inside a link, a button, a label, or a summary.
- `ShellStep.svelte`, which S-1071 added under a refusal and a failed action, stays text: flai gives it two fixed reasons, which name no item. So do the assistant's permissions, whose words are fixed.
- Titles in a list stay text, as TH-1584 has it: a story's and a task's on `ActivityView`, and a conversation's on its tile and in its menu.
- The links to a story's page that `WaiverAsk` and `ActivityView` draw today stay as they are.

Not settled here: flai's messages cite system-flow's own ADRs, whose links would open the wrong ADR or none in another project. That is TH-1740.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `Refusal.svelte`, `ActionButton.svelte`, `WaiverAsk.svelte`, `ForecastEdit.svelte`, and their tests | Declared. Criteria 1, 2, and 5. Layout: E-0043's components, each with flai's text in plain braces. |
| `AgentStream.svelte`, `ActivityView.svelte`, `OpenQuestions.svelte`, and their tests | Declared. Criteria 3 and 5. Layout: each draws its text in plain braces. |
| `AssistantChat.svelte`, `routes/assistant/+page.svelte`, and their tests | Declared. Criteria 4 and 5. Layout: the same. It also settles the assistant page's conversation message that S-1048's sweep was to check. |
| `lib/idlinks.ts` and its test | Criterion 3, approved on TH-1741. S-1048 makes both files. |
| `design/system/flaiover-dashboard.md` | Approved on TH-1741, and co-change (30%). One paragraph of its own, `Cut IDs`, under S-1048's section, so the stories of the epic do not rewrite one another's lines. |

Not taken from co-change: `docs/users/flaiover.md` (68%), since S-1048 writes the user guide's paragraph; `design/system/flai-cli.md` (35%), `docs/users/flai.md` (32%), `docs/operators/index.md` (24%), and the other flai, workflow, and template files `flai touches suggest` lists, since no flai behaviour or setting changes; `routes/activity/+page.svelte`, which only draws `ActivityView` and `AgentStream`; `lib/activity.ts` and `lib/refusal.ts` with their tests, whose words stay strings; `InboxView.svelte`, which is S-1050's; `StoryAgent.svelte`, which is S-1049's and S-1053's; and the other callers, which change nothing. Not taken from layout: `lib/actions.ts`, whose words stay strings, and the components' examples files, since no prop changes. No folder touch.

Tasks and layers: a chain of three, T-4640, then T-4641, then T-4642, since all change flaiover (D-0732).

`after`: S-1049. This story reads its `LogText.svelte`, which links IDs. S-1049 waits for S-1048 itself, whose `lib/idlinks.ts` T-4641 changes, so S-1048 is on main by then and is not named.

Figures:

- Forecast 1h10m, raised from 55m: `flai forecast`'s 1h9m (158 s per unit over size 26) rounded up. The 55m rested on 124 s per unit and on flaiover stories that ran on claude-opus-5-5, such as S-1020, S-1022, and S-1032, which took 46m to 58m. This story runs on claude-opus-5-6, on which each of the 11 done stories took 138 s per unit or more. The three behind flai's figure (S-1075, S-1078, S-1085) also changed flai's code, which this story does not. It is not lowered for that, since the white space and the cut IDs need care.
- Delivery 2026-12-30T20:54Z: flai's 20:52Z for 1h9m, moved by the added 1m at flai's own pace. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator.
