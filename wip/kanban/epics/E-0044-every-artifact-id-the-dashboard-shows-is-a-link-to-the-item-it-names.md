---
id: E-0044
type: epic
nature: improvement
title: Every artifact ID the dashboard shows is a link to the item it names
status: in-progress
owner: alex
created: 2026-12-23T04:02:03Z
updated: 2026-12-30T06:12:04Z
transitions:
  - to: ready
    at: 2026-12-30T06:07:21Z
    by: alex
  - to: in-progress
    at: 2026-12-30T06:12:04Z
    by: agent-S-1048
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 8574
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 186
          output: 132513
          cache_read: 11379087
          cache_write: 401905
          cost: 0.8945
        - model: claude-opus-5-5
          input: 566
          output: 161884
          cache_read: 40485216
          cache_write: 1079682
          cost: 19.9746
        - model: claude-opus-5-6
          input: 647
          output: 368318
          cache_read: 79345048
          cache_write: 4296822
          cost: 58.4703
    - kind: orchestrator
      seconds: 2758
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 316
          output: 2121
          cache_read: 11645226
          cache_write: 1114728
          cost: 4.8028
        - model: claude-opus-5-6
          input: 326
          output: 2176
          cache_read: 15237205
          cache_write: 2367575
          cost: 22.1199
        - model: claude-sonnet-5-6
          input: 28
          output: 160
          cache_read: 682156
          cache_write: 181384
          cost: 0.4572
---
# E-0044 Every artifact ID the dashboard shows is a link to the item it names

## Outcome

Wherever flaiover shows the ID of an epic, story, task, thread, conversation, ADR, issue, or digest entry, the ID is a link to that item. The operator no longer has to copy an ID and look it up in search or on the board. The operator asked for this on 2026-12-22, through the assistant.

When this epic is done:

1. **One helper builds every link.** A single module turns an ID into its href, and a single component draws it. They replace the per-page `itemHref` helpers in `routes/charts/[kind]/+page.svelte:125` and `routes/design/+page.svelte:127`. They also replace `reasonParts` in `lib/activity.ts:255`, which links story IDs (`S-`) only, inside reasons. The targets are listed under "Link targets" below. The ADR, issue, and digest kinds need their ID resolved to a file path.
2. **Free text links its IDs.** Text from flai, such as a reason, a refusal, a why, a notice, or a summary, links every ID it names. So do rendered markdown (threads, messages, documents, narratives, item bodies, the assistant's chat) and the other places in table A. Log paths, settings pages, and repository files keep the links they have today.
3. **Every place in tables B to E links its ID**, or the epic records why it stays text.
4. **On every page, every ID other than the page's own item is a link.** Only the ID that names the page or dialog it is shown on stays text, as table F lists. Any other item that page or dialog mentions is a link, whether it appears in a list, a message, or free text. Free text and markdown cannot tell which item an ID names, so they link every ID, the page's own included. The operator settled this on 2026-12-22: thread and conversation headers become permalinks, and the rest of table F stays text.
5. **No invalid markup is added.** A board card is one `<a>`, and a link cannot sit inside another link. The parent ID and the hold line on a card need a card layout that allows a second link (see table B).

## Stories

None yet. The planner can draft them from the inventory. One possible split is in the Notes.
- S-1048 One module and one component turn every artifact ID the dashboard shows into a link to the item it names
- S-1049 flai's free text in LogText, action notices, and agent reasons links every artifact ID it names
- S-1050 The orchestrator's decisions, search snippets, inbox notes, acceptance blockers, block reasons, and the dashboard's own notices link the IDs they name
- S-1051 Rendered markdown and a document's front matter link every artifact ID they name, outside links and code
- S-1052 The board card, the merge queue, the publish banner, and the cancel and lane dialogs link every item ID they name
- S-1053 Threads, conversations, a story agent's waits, the review page, issue stories, and the ADR form link every ID they name, and a thread's or conversation's header is its permalink
- S-1054 The ops, host, design, settings, editor, and merge pages link every story ID they name
- S-1055 Every table on the charts page links each item ID it lists
- S-1082 The review page links every artifact ID its lane, job, blocker, evidence, thread, and refusal text names
- S-1083 A refusal, an action's outcome, a waiver ask, an agent's stream, an open question, and the assistant's chat link every artifact ID they name
- S-1084 The settings panels and the editors link every artifact ID in flai's answers, refusals, and check findings

## Notes

### Inventory found on 2026-12-22

The assistant compiled this by searching `flaiover/src` at commit `737bf8d27`. Line numbers are as of that commit. "Plain" means the ID is drawn as text, with no link. The places that already link are left out. They include the board card's own ID, the item page's parent and children, `TaskPlan`, `WaitTable`, `ForecastTable`, `ActivityLog`, `ActivityView`, `StoryAgentsPage`, `RolePage` runs, the ADR list, Review's thread and issue rows, the deployments story links, `Messages` from/to/awaits/shares, `Threads` anchors, and the chart rework and digest tables. The first story checks this list and completes it.

#### Link targets

| Kind | Pattern | Target |
|------|---------|--------|
| Epic, story, task | `E-`, `S-`, `T-` and digits | `resolve('/items/[id]', { id })` |
| Thread | `TH-` and digits | `/threads?thread=<id>`, or `/items/<item>?thread=<id>` as `lib/server/inbox.ts:86` builds it |
| Conversation | `MS-` and digits | `/messages#<id>`, as `BoardCard.svelte:280` builds it |
| ADR | `ADR-` and digits | `/docs/design/adrs/<file>.md`: path from `/api/adrs`, as `routes/adrs/+page.svelte` does with `link()` |
| Issue | `I-` and digits | `/docs/design/issues/<file>.md`: path through `issueDocPath` (`lib/issues.ts:136`), which needs a lookup from ID to path |
| Digest entry | `D-` and digits | `/docs/design/digest/D-nnnn-<slug>.md`: needs a lookup from ID to path |

IDs have four digits, but test fixtures keep three ([ADR-0017](../../../design/adrs/0017-four-digit-ids.md)), so the pattern takes three or more. An ID inside a log path or a repository path stays part of that path's link, as `reasonParts` already handles it.

#### A. Shared free-text renderers: one change covers every caller

| Where | What it shows | Note |
|-------|---------------|------|
| `lib/components/LogText.svelte` | flai's free text: statuses, whys, errors, recommendations, inbox details, activity summaries, run whys, agent stream lines | Links log paths only. Used 51 times in 22 files, among them `InboxView`, `AgentPage`, `AgentStream`, `ActivityLog`, `DeploymentRow`, `ImageJob`, `Review`, `RolePage`, and the ops pages |
| `lib/components/DismissibleNotice.svelte` | Action notices, such as the board's `S-nnnn → review`, `… accepted: released …`, `… and N under it: …`, finalize, block, unblock, and the refused lists (`routes/board/+page.svelte:492`–`657`), and the ADR page's `ADR-nnnn accepted` (`routes/adrs/+page.svelte:49`) | Links log paths, plus repository files when given `links`. Used 6 times |
| `lib/markdown.ts` `render` / `markdownInto` | Thread entries (`Threads.svelte:341`), conversation entries (`Messages.svelte:209`), documents and ADR, issue, and digest bodies (`routes/docs/[...path]`), item bodies and narratives (`routes/items/[id]`, `Review`), the assistant's chat (`AssistantChat.svelte:174`), and the editor previews | Has a `log_links` core rule. An ID rule beside it would link bare IDs in prose, but not inside links or fenced code |
| `lib/activity.ts:255` `reasonParts` | Reasons in `StoryAgent.svelte:170` and `HostAgentNotice.svelte:72` | Links `S-` IDs only. Widen it to every kind, or replace it with the shared helper |
| `lib/components/OrchestratorPanel.svelte:147` | The orchestrator's last decisions, `{d.summary}` | Plain text, not even `LogText` |
| `routes/search/+page.svelte:85` | Search hit snippet | Plain |
| `lib/components/InboxView.svelte:111` | Inbox notes | Plain |
| `lib/components/AcceptConfirm.svelte:109` | What blocks an acceptance, as flai says it | Plain |
| `routes/items/[id]/+page.svelte:774` | A block's reason in History | Plain |
| `PlannerPanel.svelte:82`, `PlanAction.svelte:54`, `RolePage.svelte:201` | `planner started for E-nnnn …` and `… to run the role on S-nnnn …` notices | Plain strings |
| `NewItemForm.svelte:291`, `design/ProposeChange.svelte:121`, `:133` | `S-nnnn was created, but moving it … was refused` | Plain strings |
| `routes/ops/deployments/+page.svelte:180`–`192` | Checks and deploy request answers: `S-nnnn's checks are queued …` | Plain strings |

#### B. Board, merge queue, publishing

| Where | ID | Note |
|-------|----|------|
| `BoardCard.svelte:384` | The card's parent epic | Inside the card's `<a>`: needs a layout that allows a second link, such as a stretched link, or a link outside the anchor |
| `BoardCard.svelte:331` (`holdLine`, `lib/activity.ts:220`) | Stories a held card waits for | Also inside the card's `<a>` |
| `BoardCard.svelte:398` (`askedLine`, `activity.ts:226`) | The story whose agent was asked | Outside the anchor. The conversation beside it already links |
| `BoardCard.svelte:406` (`shareLine`, `activity.ts:236`) | The holder story a card shares paths with | Outside the anchor |
| `MergeQueue.svelte:424`–`426` | Stories in the batch | Plain |
| `MergeQueue.svelte:452` | Stories in each bisection step | Joined list, plain |
| `MergeQueue.svelte:486` | Each eligible story in queue order | Plain |
| `MergeQueue.svelte:503` | Each held-back story | Plain |
| `MergeQueue.svelte:539` | Each story closing out | Plain |
| `PublishBanner.svelte:117` | Stories left out of any release | Plain |
| `PublishBanner.svelte:133` | Items in each component's release plan | Joined list, plain |
| `LaneMoveDialog.svelte:84` | Each story the lane move would move | Inside a checkbox label |
| `CancelConfirm.svelte:119` | Each item the cancellation takes along | Plain |
| `CancelConfirm.svelte:127` | Items among them in review | Joined list, plain |
| `CancelConfirm.svelte:137` | Threads the cancellation resolves | Joined list, plain |
| `CancelConfirm.svelte:143` | Items whose narrative, branch, or worktree is left behind | Plain |

#### C. Items, review, issues, ADRs, threads, messages

| Where | ID | Note |
|-------|----|------|
| `Messages.svelte:200` | The story an entry was written from | Plain |
| `StoryAgent.svelte:228` | The thread a waiting agent asked in ("It asked in TH-nnnn") | Plain |
| `StoryAgent.svelte:237` | Conversations the agent waits in | Joined list, plain. The stories beside them link |
| `AgentStopConfirm.svelte:59` | The thread the agent waits for an answer on | Plain |
| `Review.svelte:1588` | Issues to make stories for, in the release plan | Joined list, plain |
| `Review.svelte:1881` | The issue a story was made from ("from I-nnnn") | Plain. The new story links |
| `Review.svelte:1895` | Issues no story could be made for | Plain |
| `IssueStories.svelte:234` | The issue a story was made from | Plain |
| `IssueStories.svelte:247` | Issues no story could be made for | Plain |
| `IssueStories.svelte:285` | Each issue recorded on a story's branch | Plain. The recording story links |
| `NewAdrForm.svelte:171` | Each ADR in the supersedes and refines pickers | Inside a checkbox label |
| `routes/docs/[...path]/+page.svelte:193` | Front matter values, such as an ADR's `supersedes`, `superseded_by`, and `refines`, an issue's story, or a digest entry's source | Every value is drawn as `String(v)` |

#### D. Ops, host, design, settings

| Where | ID | Note |
|-------|----|------|
| `HostAgentNotice.svelte:102`, `:109`, `:117` | The story an agent was started for, failed for, or ended for | Plain |
| `routes/ops/deployments/+page.svelte:690` | The story whose deploy the limit refused | Plain |
| `routes/ops/deployments/+page.svelte:1043` | The story whose kluster job holds the lock | Plain |
| `HostCleanup.svelte:192` (`note`, `:80`) | The story of a cache folder up for removal | Plain |
| `routes/design/+page.svelte:713`, `:723` | The story whose design system is read | Plain |
| `design/ProposalCompare.svelte:69`, `:72`, `:80`, `:105`, `:122`, `:127` | The proposal's story | Plain |
| `ImportPrompt.svelte:118` | The story an import's formula made | In `<code>` |
| `SettingsPanel.svelte:734` | The story whose shared-path claim was checked | Plain |
| `DocEditor.svelte:352`, `explorer/SourcePicker.svelte:85` | The story in `story/S-nnnn`, the branch an edit saves on | Plain. The story ID could link inside the branch name |
| `routes/merge/[id]/+page.svelte:312` | "No rebase merge of S-nnnn is open" | Plain. The item page and review page link beside it |

#### E. Charts

| Where | ID | Note |
|-------|----|------|
| `routes/charts/[kind]/+page.svelte:683` | Each story in the cost-of-delay order table | Plain |
| `routes/charts/[kind]/+page.svelte:814` | Most-revalidated stories per week, in the rework table | Joined list, plain. The rework stories table at `:502` links |
| `routes/charts/[kind]/+page.svelte:895`, `:902` | Each item in the usage and cost tables | Plain |
| `routes/charts/[kind]/+page.svelte:957` | Each item in the timer table | Plain |
| `routes/charts/[kind]/+page.svelte:974` | Each item in the completed items table | Plain |

#### F. IDs on the page or dialog they name: settled by the operator on 2026-12-22

Only these IDs, each naming the page or dialog it is shown on, may stay text. Every other ID on the same page or dialog is a link, as tables A to E list.

| Where | ID | Decision |
|-------|----|----------|
| `Threads.svelte:288` | The thread's own ID in its header | Permalink to `/threads?thread=<id>` |
| `Messages.svelte:130` | The conversation's own ID in its header | Permalink to `/messages#<id>` |
| `routes/items/[id]/+page.svelte:517` | The item's ID in its own heading | Stays text |
| `Review.svelte:1858`, `:1866`, `:1902`, `:2105`, `:2114` | The reviewed story. The heading's title already links to the item page | Stays text |
| `routes/merge/[id]/+page.svelte:218` | The story in the merge page heading. Line `:246` links it | Stays text |
| `ItemEditor.svelte:360`, `:371`, `:498` | The item being edited | Stays text |
| `AcceptConfirm.svelte:94`, `:148`, `CancelConfirm.svelte:100`, `:133`, `AgentStopConfirm.svelte:54`, `:74`, `AcceptFindings.svelte:73`, `DeploymentRow.svelte:381` | The item a confirmation dialog acts on | Stays text |
| `IssueActions.svelte:95`, `:98`, `:171`, `:175` | The issue whose document page this is | Stays text |

#### Cannot hold a link: left as text

- `<option>` elements in pickers: `EpicFilter.svelte:26`, `ItemEditor.svelte:403`, `NewItemForm.svelte:332`, `DeploySettings.svelte:504`, `design/ProposeChange.svelte:158`, `explorer/SourcePicker.svelte:78`, `routes/charts/[kind]/+page.svelte:588`, `routes/ops/deployments/+page.svelte:474`.
- `title`, `aria-label`, and `<svelte:head>` titles.
- The browser's own `prompt()` and `confirm()`: `routes/board/+page.svelte:625`, `routes/adrs/+page.svelte:39`.
- The chart canvases in `Chart.svelte`.
- Raw logs in the log viewer, unless the operator wants them linked too.

### One possible split

1. The ID link module and component, with every kind's target and the lookup from ID to path for ADRs, issues, and digest entries. It records the rule in `design/system/flaiover-dashboard.md`.
2. Free text: `LogText`, `DismissibleNotice`, the markdown rule, `reasonParts`, and the rest of table A.
3. Board, merge queue, and publishing (table B), including the card layout that allows a second link.
4. Items, review, issues, ADRs, threads, and messages (table C), and the thread and conversation permalinks of table F.
5. Ops, host, design, settings, and charts (tables D and E).
- 2026-12-30T06:07:21Z: moved to ready: follows S-1048, which moved to ready
- 2026-12-30T06:12:04Z: moved to in-progress: follows S-1048, which moved to in-progress
