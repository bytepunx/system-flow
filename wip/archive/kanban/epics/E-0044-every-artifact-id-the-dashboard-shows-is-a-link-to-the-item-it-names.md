---
id: E-0044
type: epic
nature: improvement
title: Every artifact ID the dashboard shows is a link to the item it names
status: done
owner: alex
created: 2026-12-23T04:02:03Z
updated: 2026-12-30T15:51:48Z
transitions:
  - to: ready
    at: 2026-12-30T06:07:21Z
    by: alex
  - to: in-progress
    at: 2026-12-30T06:12:04Z
    by: agent-S-1048
  - to: review
    at: 2026-12-30T15:50:23Z
    by: flai
  - to: validate
    at: 2026-12-30T15:50:23Z
    by: flai
  - to: done
    at: 2026-12-30T15:51:48Z
    by: orchestrator
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
usage:
  source: sum
  seconds: 38791
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 47
      test_runs: 5
      hand_edits: 1
      work: 1027
  subagents:
    - type: explorer
      runs: 1
      calls: 10
      cost: 0.1421
      last: 2026-12-30T06:14:24Z
    - type: general-purpose
      runs: 23
      calls: 596
      cost: 25.1402
      last: 2026-12-30T11:43:10Z
    - type: verifier
      runs: 26
      calls: 227
      cost: 11.0954
      last: 2026-12-30T15:33:01Z
  models:
    - model: claude-haiku-5-5
      input: 22
      output: 21966
      cache_read: 894078
      cache_write: 144570
      cost: 0.1421
    - model: claude-opus-5-5
      input: 12728
      output: 830124
      cache_read: 259260366
      cache_write: 5297163
      cost: 105.4497
    - model: claude-opus-5-6
      input: 9593
      output: 179223
      cache_read: 24194133
      cache_write: 1816278
      cost: 21.8366
    - model: claude-sonnet-5-6
      input: 512
      output: 241050
      cache_read: 17242623
      cache_write: 2783836
      cost: 11.0954
  strategic:
    - kind: planner
      seconds: 8632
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
          input: 659
          output: 372598
          cache_read: 80125452
          cache_write: 4504566
          cost: 60.374
    - kind: orchestrator
      seconds: 4135
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 316
          output: 2121
          cache_read: 11645226
          cache_write: 1114728
          cost: 4.8028
        - model: claude-opus-5-6
          input: 509
          output: 3465
          cache_read: 21383992
          cache_write: 3839148
          cost: 31.6635
        - model: claude-sonnet-5-6
          input: 168
          output: 952
          cache_read: 5604289
          cache_write: 1064060
          cost: 3.5212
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
| `routes/charts/[kind]/+page.svelte:385` | A failed read of the statistics, `{error}`, as flai says it | Plain, not `LogText`. Raised on TH-1737. Found by S-1048 |
| `lib/components/AgentPage.svelte:347`–`349` | A failed reload of an agent's page, `{error}`, as flai says it | Plain, not `LogText`. Raised on TH-1752. Found by S-1048 |
| `lib/components/UpgradeBlock.svelte:147` | A rebase-merge block's note, as its agent wrote it, on `/merge/[id]` | Plain, not `LogText`. Found by S-1048 at `a000904ec` |
| `lib/components/UpgradeBlock.svelte:213`, `:201` | Each message of a block's conversation, and flai's error for a block action | Plain, not `LogText`. Found by S-1048 at `a000904ec` |
| `lib/components/LogFeed.svelte:235`, `:220` | A step's reason, and the feed's error | Plain, not `LogText`. Found by S-1048 at `a000904ec` |
| `routes/workflow/[role]/+page.svelte:123`, `:160`, `:175`, the `{error}` and `{settingsError}` of `routes/workflow/analyzer`, `assistant`, `orchestrator`, and `planner`, `routes/agents/[agent]/+page.svelte:80`, `:95`, `routes/ops/klusters/+page.svelte:406`, `:571`, `:740`, `routes/inbox/+page.svelte:35`, `routes/+page.svelte:110` | A failed read, as flai says it, as the two rows above | Plain, not `LogText`. Found by S-1048 at `a000904ec` |
| Titles drawn as plain text, such as `routes/adrs/+page.svelte:98`, `lib/components/DeploymentRow.svelte:246`, `lib/components/ForecastTable.svelte:25`, and `lib/components/IssueReport.svelte:158` | An item's, an ADR's, or an issue's title that names an ID, as five ADR titles do | Plain. A title drawn inside a link to its own item cannot hold another link, so only a title drawn as text can. Found by S-1048 at `a000904ec`, by a search, not a full count: the row stands for titles as a class |
| `lib/components/ShellStep.svelte:47`, `lib/components/Actions.svelte:118`, `:125` | flai's reason for a step kept to a shell on the host, under a refusal, and the label of an action that is off or not offered, drawn outside a button | Plain, not `LogText`. Found by S-1083's review at `73cc31582`; no story of this epic names them |
| `routes/assistant/+page.svelte:447` | The title of the conversation the delete dialog asks about, which can name an ID | Plain. The dialog acts on the conversation, not on the item its title names. Found by S-1083's review at `73cc31582`; no story of this epic names it |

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
| `MergeQueue.svelte:541` | The story a set-aside row names ("Set aside: S-nnnn's changes are in the stash") | Plain. Found by S-1048 |
| `routes/board/+page.svelte:786` | The pull order, `pull order: S-nnnn, S-nnnn` | Joined list, plain. Found by S-1048 |
| `MergeQueue.svelte:498` | The stories in the batch that fills until the window ends | Joined list, plain. Found by S-1048 |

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
| `IssueStories.svelte:285` | Each issue recorded on a story's branch | Plain. The recording story links. Stays text, as the operator confirmed on TH-1735 for S-1053: `/go` and the documents page read main, so the link would answer not found until the story is accepted, and a branch may reuse an ID main holds for another issue |
| `NewAdrForm.svelte:171` | Each ADR in the supersedes and refines pickers | Inside a checkbox label |
| `routes/docs/[...path]/+page.svelte:193` | Front matter values, such as an ADR's `supersedes`, `superseded_by`, and `refines`, an issue's story, or a digest entry's source | Every value is drawn as `String(v)` |
| `Threads.svelte:487` | The story a waiver ask holds out of review, in the label of the resolve form ("S-nnnn stays out of review until …") | Plain. Found by S-1048 |
| `IssueStories.svelte:83`, `:98` (`uncommitted`) | The story in a note about a story's branch ("the issue not committed on S-nnnn's branch") | Plain string. Found by S-1048 |
| `IssueActions.svelte:197`, `IssueReport.svelte:179` | flai's refusal to record, close, or report an issue, which can name the story given | Plain, not `LogText`. Found by S-1048 at `a000904ec` |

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
| `explorer/ExampleList.svelte:170` | The story in `story/S-nnnn`, the branch a saved example is committed on | Plain, as the row above. Found by S-1048 |
| `routes/ops/deployments/+page.svelte:681`, `:688` | The stories in progress holding a namespace, and those kept from review | Joined lists, plain. Found by S-1048 |
| `routes/merge/[id]/+page.svelte:312` | "No rebase merge of S-nnnn is open" | Plain. The item page and review page link beside it |

#### E. Charts

| Where | ID | Note |
|-------|----|------|
| `routes/charts/[kind]/+page.svelte:683` | Each story in the cost-of-delay order table | Plain |
| `routes/charts/[kind]/+page.svelte:814` | Most-revalidated stories per week, in the rework table | Joined list, plain. The rework stories table at `:502` links |
| `routes/charts/[kind]/+page.svelte:895`, `:902` | Each item in the usage and cost tables | Plain |
| `routes/charts/[kind]/+page.svelte:957` | Each item in the timer table | Plain |
| `routes/charts/[kind]/+page.svelte:974` | Each item in the completed items table | Plain |
| `routes/charts/[kind]/+page.svelte:594` | Ready stories left out of the cost-of-delay order | Joined list, plain. Found by S-1048 |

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
- A menu's group heading: `CardMenu.svelte:59` heads the card menu with the card it acts on. The menu's entries are its controls, and the heading names the card it opened on, as a confirmation dialog names its item. Found by S-1048.
- An ID directly before or after `…` or `...`: flai cuts a stream line, a conversation's title, and a search snippet at a character count and marks the cut with `…`, so the ID there may be part of a longer one, as `S-108…` is of `S-1083`, and would link another item. `flai check` cuts the line a markdown finding quotes to 30 characters with `...`, so an ID beside it may be cut too. A whole ID beside either mark cannot be told from a cut one, so it stays text too. S-1083, as approved on TH-1741, and S-1084, as approved on TH-1742.
- The Projects section of `SettingsPanel.svelte`: its text, flai's answers included, is about other projects, whose IDs would open this project's items. S-1084, as approved on TH-1742.
- Not an artifact ID: the assistant's conversation on its role page, `routes/workflow/assistant/+page.svelte:125` and `:179`. An assistant conversation is kept in flai serve's state folder under an ID of its own, not an `MS-` conversation under `wip/messages`, so it is none of the epic's kinds. Found by S-1048.

S-1048 checked this inventory against `flaiover/src` at `4ec0ad1f5`. The rows marked "Found by S-1048" are what it added, with their line numbers at that commit, not at `737bf8d27`, or at `a000904ec` where the row says so. Some of them a later story of this epic already names in its criteria, such as the pull order, the deployments page's lists, and `IssueStories`' notes. They are listed here so the inventory is whole. Everything else it found plain is listed above, or is held by S-1082, S-1083, or S-1084 in their criteria.

### One possible split

1. The ID link module and component, with every kind's target and the lookup from ID to path for ADRs, issues, and digest entries. It records the rule in `design/system/flaiover-dashboard.md`.
2. Free text: `LogText`, `DismissibleNotice`, the markdown rule, `reasonParts`, and the rest of table A.
3. Board, merge queue, and publishing (table B), including the card layout that allows a second link.
4. Items, review, issues, ADRs, threads, and messages (table C), and the thread and conversation permalinks of table F.
5. Ops, host, design, settings, and charts (tables D and E).
- 2026-12-30T06:07:21Z: moved to ready: follows S-1048, which moved to ready
- 2026-12-30T06:12:04Z: moved to in-progress: follows S-1048, which moved to in-progress
- 2026-12-30T15:50:23Z: moved to review: follows S-1054, which moved to validate
- 2026-12-30T15:50:23Z: moved to validate: follows S-1054, which moved to validate
- 2026-12-30T15:51:48Z: moved to done: follows S-1054, which moved to done
