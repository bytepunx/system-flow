---
id: S-1053
type: story
nature: improvement
title: Threads, conversations, a story agent's waits, the review page, issue stories, and the ADR form link every ID they name, and a thread's or conversation's header is its permalink
status: done
parent: E-0044
owner: alex
created: 2026-12-23T05:53:08Z
updated: 2026-12-30T12:02:05Z
transitions:
  - to: ready
    at: 2026-12-30T06:08:55Z
    by: alex
  - to: in-progress
    at: 2026-12-30T09:48:45Z
    by: agent-S-1053
  - to: review
    at: 2026-12-30T11:57:15Z
    by: agent-S-1053
  - to: validate
    at: 2026-12-30T12:00:57Z
    by: flai
  - to: done
    at: 2026-12-30T12:02:05Z
    by: orchestrator
blocked:
  - from: 2026-12-30T09:48:49Z
    until: 2026-12-30T10:28:37Z
    reason: awaiting the operator on TH-1735
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/components/Messages.svelte, flaiover/src/lib/components/Messages.svelte.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/AgentStopConfirm.svelte, flaiover/src/lib/components/AgentStopConfirm.svelte.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0599-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md, design/issues/summary.md, design/issues/I-0600-the-api-projects-side-by-side-test-s-0186-fails-a-close-out-when-the-host-is.md]
after: [S-1048, S-1049]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7345
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 12
      work: 256
  subagents:
    - type: general-purpose
      runs: 4
      calls: 91
      cost: 2.2486
      last: 2026-12-30T10:12:14Z
    - type: verifier
      runs: 3
      calls: 27
      cost: 1.2516
      last: 2026-12-30T11:46:41Z
  models:
    - model: claude-opus-5-5
      input: 2483
      output: 162513
      cache_read: 59264481
      cache_write: 892245
      cost: 21.3551
    - model: claude-sonnet-5-6
      input: 60
      output: 32502
      cache_read: 2116315
      cache_write: 285914
      cost: 1.2516
  strategic:
    - kind: planner
      seconds: 818
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 38
          output: 9202
          cache_read: 1202808
          cache_write: 60231
          cost: 0.9066
        - model: claude-opus-5-6
          input: 58
          output: 33425
          cache_read: 8425448
          cache_write: 357124
          cost: 5.2108
    - kind: orchestrator
      seconds: 403
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 34
          output: 203
          cache_read: 1179037
          cache_write: 136403
          cost: 0.4952
        - model: claude-opus-5-6
          input: 42
          output: 225
          cache_read: 1699420
          cache_write: 377478
          cost: 2.6097
        - model: claude-sonnet-5-6
          input: 18
          output: 109
          cache_read: 490302
          cache_write: 95350
          cost: 0.3088
forecast:
  duration: 1h
  delivery: 2026-12-30T11:32:00Z
  basis: "Its own forecast of 1h; 3rd in the pull order with an in-progress limit of 4, behind S-1050, S-1054, S-1089, S-1090, S-0241 and S-1052."
  by: flai
  at: 2026-12-30T09:18:24Z
finalized:
  by: alex
  at: 2026-12-30T06:07:47Z
evidence:
  - criterion: "A thread's own ID in its header in `Threads.svelte` links to `/threads?thread=<id>`, and a conversation's own ID in its header in `Messages.svelte` links to `/messages#<id>`. Each link opens the thread or the conversation it names, whether that is open, resolved, or closed. An ID that either's title names links too."
    commit: 612d1b8e09600d52ae8489807ea653a2c9b69257
    files: [flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Messages.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/components/Messages.svelte.test.ts]
    test: "close-out passed at 612d1b8e0 (flaiover tier): Threads/Messages tests for header permalinks, title IDs, resolved thread and closed conversation opened from a link, item change, late reads, unknown ID, failed read"
    by: agent-S-1053
    at: 2026-12-30T11:57:02Z
  - criterion: "`Messages.svelte` links the story each entry was written from."
    commit: 612d1b8e09600d52ae8489807ea653a2c9b69257
    files: [flaiover/src/lib/components/Messages.svelte, flaiover/src/lib/components/Messages.svelte.test.ts]
    test: "close-out passed at 612d1b8e0: Messages.svelte.test.ts entry story links to /items/<id>"
    by: agent-S-1053
    at: 2026-12-30T11:57:02Z
  - criterion: "`StoryAgent.svelte` links the thread a waiting agent asked in and each conversation it waits in. `AgentStopConfirm.svelte` links the thread the agent waits on and the IDs in flai's refusal; the item it acts on stays text."
    commit: 612d1b8e09600d52ae8489807ea653a2c9b69257
    files: [flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/AgentStopConfirm.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/AgentStopConfirm.svelte.test.ts]
    test: "close-out passed at 612d1b8e0: StoryAgent and AgentStopConfirm tests for thread and conversation links, refusal IDs, and the acted-on story staying text"
    by: agent-S-1053
    at: 2026-12-30T11:57:02Z
  - criterion: "`NewAdrForm.svelte` links each ADR in its supersedes and refines pickers, and a click on the link opens the ADR in a new tab rather than toggling the box."
    commit: 612d1b8e09600d52ae8489807ea653a2c9b69257
    files: [flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts]
    test: "close-out passed at 612d1b8e0: NewAdrForm tests for picker links with target=_blank, the box unchanged on click, and the both-line ADR links"
    by: agent-S-1053
    at: 2026-12-30T11:57:02Z
  - criterion: "`design/system/flaiover-dashboard.md` gains one paragraph, `Thread and conversation headers`, under `### Links to artifact IDs`."
    commit: 612d1b8e09600d52ae8489807ea653a2c9b69257
    files: [design/system/flaiover-dashboard.md]
    test: "close-out passed at 612d1b8e0 (markdown, design-routes); the Thread and conversation headers paragraph is under ### Links to artifact IDs"
    by: agent-S-1053
    at: 2026-12-30T11:57:02Z
  - criterion: "`Review.svelte` links the issues in the release plan, the issue a story was made from, and the issues no story could be made for. The reviewed story's own ID stays text, as table F says. An issue main does not hold yet stays text."
    commit: 612d1b8e09600d52ae8489807ea653a2c9b69257
    files: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts]
    test: "close-out passed at 612d1b8e0: Review tests link main's issues in the release plan and Issues list with branch-only ones as text, plus made-from and failed issues; issues.test.ts onMain by document path, reused ID included"
    by: agent-S-1053
    at: 2026-12-30T11:57:02Z
  - criterion: "`IssueStories.svelte` links the issue a story was made from, the issues no story could be made for, and the story named in its notes about a story's branch. An issue recorded on a story's branch stays text, since main does not hold it yet. The story beside it links."
    commit: 612d1b8e09600d52ae8489807ea653a2c9b69257
    files: [flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts]
    test: "close-out passed at 612d1b8e0: IssueStories tests link main issues and the branch's story, and keep a branch issue as text in the line and in flai's wording that names it"
    by: agent-S-1053
    at: 2026-12-30T11:57:02Z
  - criterion: "Component tests cover each of these. `AgentStopConfirm.svelte` gains a test file."
    commit: 612d1b8e09600d52ae8489807ea653a2c9b69257
    files: [flaiover/src/lib/components/AgentStopConfirm.svelte.test.ts, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/components/Messages.svelte.test.ts, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte.test.ts]
    test: "close-out passed at 612d1b8e0, flaiover tier (vitest, svelte-check, lint); new AgentStopConfirm.svelte.test.ts"
    by: agent-S-1053
    at: 2026-12-30T11:57:02Z
---
# S-1053 Threads, conversations, a story agent's waits, the review page, issue stories, and the ADR form link every ID they name, and a thread's or conversation's header is its permalink

## Goal

The item, review, issue, ADR, thread, and conversation views link every ID they show that does not name the view itself. A thread's header and a conversation's header become permalinks to themselves, as the operator settled on 2026-12-22.

This is table C of E-0044's inventory, without its front matter row, and the two permalinks of table F.

## Acceptance criteria

- [x] A thread's own ID in its header in `Threads.svelte` links to `/threads?thread=<id>`, and a conversation's own ID in its header in `Messages.svelte` links to `/messages#<id>`. Each link opens the thread or the conversation it names, whether that is open, resolved, or closed. An ID that either's title names links too.
- [x] `Messages.svelte` links the story each entry was written from.
- [x] `StoryAgent.svelte` links the thread a waiting agent asked in and each conversation it waits in. `AgentStopConfirm.svelte` links the thread the agent waits on and the IDs in flai's refusal; the item it acts on stays text.
- [x] `Review.svelte` links the issues in the release plan, the issue a story was made from, and the issues no story could be made for. The reviewed story's own ID stays text, as table F says. An issue main does not hold yet stays text.
- [x] `IssueStories.svelte` links the issue a story was made from, the issues no story could be made for, and the story named in its notes about a story's branch. An issue recorded on a story's branch stays text, since main does not hold it yet. The story beside it links.
- [x] `NewAdrForm.svelte` links each ADR in its supersedes and refines pickers, and a click on the link opens the ADR in a new tab rather than toggling the box.
- [x] Component tests cover each of these. `AgentStopConfirm.svelte` gains a test file.
- [x] `design/system/flaiover-dashboard.md` gains one paragraph, `Thread and conversation headers`, under `### Links to artifact IDs`.

## Tasks
- T-4472 A thread's and a conversation's header are permalinks, and a conversation entry links the story it was written from
- T-4473 A story agent's waits and the agent stop dialog link the thread and conversations they name
- T-4474 The review page, issue stories, and the new ADR form link the issues, stories, and ADRs they name
- T-4477 The dashboard design says a thread's and a conversation's header are permalinks
- T-4697 The review page links an issue only when main holds its document, judged by its path

## Notes

The epic's proposed story 4. The front matter row of table C, on the documents page, goes with the markdown story, S-1051, since both render a document. The explorer found `IssueStories.svelte`'s notes about a story's branch outside the inventory.

An ADR in the form's pickers opens in a new tab so the form keeps what the operator has typed.

Criteria 4 and 5 were changed by agent-S-1053 on 2026-12-30, in the words planner-S-1053 proposed on TH-1735, once the operator confirmed the orchestrator's recommendation of change 2 there (alex, 2026-12-30T10:28:36Z). The dashboard's document pages and `/go` read main, so a link to an issue only a story's branch holds would answer not found, and a branch may reuse an ID main holds for another issue. Whether main holds an issue is judged by its document's path, not its ID alone.

### Planning

Revisited by planner-S-1053 on 2026-12-29, against main at `4e3a69bbb`. The four tasks and three layers hold. What the code says about the plan (TH-1735):

- `/threads` and `/messages` load only open threads and conversations, so a permalink to a resolved or closed one opens nothing. Criterion 1, T-4472, and T-4477 now cover it, as approved.
- `/go/<id>` and `/docs/<path>` read main, so an issue that only a story's branch holds has no page to link to, and a branch may reuse an ID main holds. The proposal that such an ID stays text would change criteria 4 and 5 and T-4474, and add `lib/issues.ts` and its test to the touches. It awaits the operator on TH-1735, and neither is changed until then.
- flai's reasons in the two issue lists and the ADR form's line on a decision both superseded and refined are plain text no other story lists. T-4474 takes them. The form's other refusals and check findings are S-1084's.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `Threads.svelte`, `Messages.svelte`, and their tests | Declared. Criteria 1, 2, and 7: table C's and table F's rows. |
| `StoryAgent.svelte` and its test | Declared. Criterion 3: table C's rows. S-1049 changes its reasons, on other lines. |
| `AgentStopConfirm.svelte` and `AgentStopConfirm.svelte.test.ts` (new test) | Declared. Criteria 3 and 7. The test file is still missing on main. |
| `Review.svelte`, `IssueStories.svelte`, `NewAdrForm.svelte`, and their tests | Declared. Criteria 4, 5, 6, and 7: table C's rows and the explorer's two finds in `IssueStories.svelte`. |
| `design/system/flaiover-dashboard.md` | Declared, design. Criterion 8. Its own paragraph under S-1048's section, which main does not have yet, and the Views rows of the two pages. |
| `docs/users/flaiover.md` | Co-change (59%). Its Threads and Messages sections say what a link opens. S-1048 writes another paragraph there. |

Not taken from co-change: `routes/items/[id]/+page.svelte` (8%), whose own heading ID stays text and whose block reason S-1050 changes; `lib/review.ts` (5%), since the review data does not change; `lib/activity.ts` (4%), which S-1049 changes. The flai-side documents co-change lists (`flai-cli.md`, `docs/users/flai.md`, `docs/operators/index.md`) are not taken: the story changes no command.

Not taken from layout: the components' `*.examples.json`, since no prop changes. No folder touch.

Tasks and layers: T-4472; then T-4473 and T-4477; then T-4474. T-4472, T-4473, and T-4474 share no path, but all three change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732), so they run in turn. T-4477 changes only documents, and describes T-4472's permalinks.

`after`: S-1048. This story reads its `IdLink.svelte`, `lib/idlinks.ts`, its `/go` route, through which issues and ADRs link, and its `### Links to artifact IDs` section in `design/system/flaiover-dashboard.md`, under which T-4477 writes. And S-1049: this story reads its `LogText.svelte`, which links IDs, for the titles, flai's reasons, and the stop dialog's refusal.

Left to other stories: the rest of the review page's text is S-1082's, and `WaiverAsk`, which `Threads.svelte` draws, is S-1083's.

Figures:

- Forecast 1h, raised from `flai forecast`'s 48m (124 s per unit over size 23) for the second read that opens a resolved thread or a closed conversation, the new test file, and the ADR pickers. Four done flaiover-only stories of five to seven criteria and nine to 32 touches took 31m to 58m of agent time (S-1066, S-1022, S-1032, S-1020), and this one has eight criteria.
- Delivery 2026-12-30T12:34Z: flai's 12:22Z for 48m, moved by the added 12m. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it, since neither S-1053 nor E-0044 has inputs; the epic's input is asked on TH-1583, which awaits the operator.
- 2026-12-30T12:00:57Z: moved to validate: approved by orchestrator at 2026-12-30T11:59:32Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 612d1b8e09600d52ae8489807ea653a2c9b69257
- Lane: S-1053-20261230T120058Z
- Enqueued verified: 612d1b8e09600d52ae8489807ea653a2c9b69257
- At: 2026-12-30T12:02:05Z

Verdict: pass, all 8 criteria met, verified at 612d1b8e09600d52ae8489807ea653a2c9b69257

- 1: flaiover/src/lib/components/Threads.svelte, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/components/Messages.svelte, flaiover/src/lib/components/Messages.svelte.test.ts
- 2: flaiover/src/lib/components/Messages.svelte, flaiover/src/lib/components/Messages.svelte.test.ts
- 3: flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/AgentStopConfirm.svelte, flaiover/src/lib/components/AgentStopConfirm.svelte.test.ts
- 4: flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/issues.ts, flaiover/src/lib/issues.test.ts
- 5: flaiover/src/lib/components/IssueStories.svelte, flaiover/src/lib/components/IssueStories.svelte.test.ts
- 6: flaiover/src/lib/components/NewAdrForm.svelte, flaiover/src/lib/components/NewAdrForm.svelte.test.ts
- 7: flaiover/src/lib/components/AgentStopConfirm.svelte.test.ts, flaiover/src/lib/components/Threads.svelte.test.ts, flaiover/src/lib/components/Messages.svelte.test.ts, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/IssueStories.svelte.test.ts, flaiover/src/lib/components/NewAdrForm.svelte.test.ts, flaiover/src/lib/issues.test.ts
- 8: design/system/flaiover-dashboard.md
