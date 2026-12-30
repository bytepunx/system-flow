---
id: S-1049
type: story
nature: improvement
title: flai's free text in LogText, action notices, and agent reasons links every artifact ID it names
status: done
parent: E-0044
owner: alex
created: 2026-12-23T05:52:17Z
updated: 2026-12-30T09:01:51Z
transitions:
  - to: ready
    at: 2026-12-30T06:08:33Z
    by: alex
  - to: in-progress
    at: 2026-12-30T07:56:48Z
    by: agent-S-1049
  - to: review
    at: 2026-12-30T08:59:32Z
    by: agent-S-1049
  - to: validate
    at: 2026-12-30T08:59:59Z
    by: flai
  - to: done
    at: 2026-12-30T09:01:51Z
    by: alex
blocked:
  - from: 2026-12-30T07:57:27Z
    until: 2026-12-30T08:07:53Z
    reason: awaiting the operator on TH-1756
tags: [dashboard]
topics: [dashboard]
touches: [flaiover/src/lib/components/LogText.svelte, flaiover/src/lib/components/LogText.svelte.test.ts, design/components/flaiover/src/lib/components/LogText.examples.json, flaiover/src/lib/components/DismissibleNotice.svelte, flaiover/src/lib/components/DismissibleNotice.svelte.test.ts, design/components/flaiover/src/lib/components/DismissibleNotice.examples.json, flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, design/system/flaiover-dashboard.md, flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts, flaiover/src/lib/components/Inbox.svelte.test.ts, flaiover/src/routes/board/cardmenu.svelte.test.ts]
after: [S-1048]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3775
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 4
      work: 158
  subagents:
    - type: general-purpose
      runs: 2
      calls: 23
      cost: 0.319
      last: 2026-12-30T08:12:00Z
    - type: verifier
      runs: 3
      calls: 17
      cost: 0.7587
      last: 2026-12-30T08:58:26Z
  models:
    - model: claude-opus-5-5
      input: 2123
      output: 58049
      cache_read: 41466079
      cache_write: 525261
      cost: 13.3673
    - model: claude-sonnet-5-6
      input: 40
      output: 17390
      cache_read: 893190
      cache_write: 198154
      cost: 0.7587
  strategic:
    - kind: planner
      seconds: 625
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 48
          output: 15467
          cache_read: 1981634
          cache_write: 91808
          cost: 1.4403
        - model: claude-opus-5-6
          input: 48
          output: 19533
          cache_read: 5709240
          cache_write: 266755
          cost: 3.6667
    - kind: orchestrator
      seconds: 266
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 57
          output: 331
          cache_read: 1933970
          cache_write: 216775
          cost: 0.8091
        - model: claude-opus-5-6
          input: 31
          output: 284
          cache_read: 1081151
          cache_write: 226864
          cost: 1.6499
forecast:
  duration: 45m
  delivery: 2026-12-30T09:02:00Z
  basis: "Its own forecast of 45m; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1086, S-1087, S-1088 and S-0241."
  by: flai
  at: 2026-12-30T07:29:52Z
finalized:
  by: alex
  at: 2026-12-30T06:07:32Z
evidence:
  - criterion: "`LogText.svelte` links every ID in its text through S-1048's module, beside the log paths it links today. A log path that holds an ID stays one log link."
    commit: 53721a0a0954582fcc21ecaf97405db4406c0c71
    files: [flaiover/src/lib/components/LogText.svelte, flaiover/src/lib/components/LogText.svelte.test.ts, flaiover/src/lib/idlinks.ts]
    test: "LogText.svelte.test.ts (IDs of three kinds linked, a log path holding an ID stays one log link); close-out S-1049-20261230T084902Z passed at 53721a0, flaiover tier"
    by: agent-S-1049
    at: 2026-12-30T08:59:21Z
  - criterion: "`DismissibleNotice.svelte` links every ID in its text, with or without `links`. Repository files and log paths keep their own links, and local times are still rendered."
    commit: 53721a0a0954582fcc21ecaf97405db4406c0c71
    files: [flaiover/src/lib/components/DismissibleNotice.svelte, flaiover/src/lib/components/DismissibleNotice.svelte.test.ts]
    test: "DismissibleNotice.svelte.test.ts (IDs linked with and without links, file buttons and log links kept, local time rendered); close-out S-1049-20261230T084902Z passed at 53721a0"
    by: agent-S-1049
    at: 2026-12-30T08:59:21Z
  - criterion: "`reasonParts` links every kind of ID, not only `S-`, through the module's split, and keeps its log paths and `/settings/<slug>` links. `StoryAgent.svelte` and `HostAgentNotice.svelte` draw the new parts."
    commit: 53721a0a0954582fcc21ecaf97405db4406c0c71
    files: [flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts]
    test: "activity.test.ts reasonParts with TH-/ADR- IDs, a log path and a /settings link; StoryAgent and HostAgentNotice tests draw IdLink parts; close-out at 53721a0 passed"
    by: agent-S-1049
    at: 2026-12-30T08:59:21Z
  - criterion: "Component tests show an ID of each of three kinds linked in `LogText` and `DismissibleNotice`, and a reason with a `TH-` and an `ADR-` ID linked. The examples files of `LogText` and `DismissibleNotice` gain an example with IDs."
    commit: 53721a0a0954582fcc21ecaf97405db4406c0c71
    files: [flaiover/src/lib/components/LogText.svelte.test.ts, flaiover/src/lib/components/DismissibleNotice.svelte.test.ts, flaiover/src/lib/activity.test.ts, design/components/flaiover/src/lib/components/LogText.examples.json, design/components/flaiover/src/lib/components/DismissibleNotice.examples.json]
    test: "component tests for S-, TH-, ADR- links and the reason test; flai check components.examples passed in close-out at 53721a0"
    by: agent-S-1049
    at: 2026-12-30T08:59:21Z
  - criterion: "`design/system/flaiover-dashboard.md` gains one paragraph, `Free text`, under `### Links to artifact IDs`, naming the three renderers."
    commit: 53721a0a0954582fcc21ecaf97405db4406c0c71
    files: [design/system/flaiover-dashboard.md]
    test: "Free text (S-1049) paragraph under ### Links to artifact IDs; markdown and design-routes tiers passed in close-out at 53721a0; verifier review at 53721a0"
    by: agent-S-1049
    at: 2026-12-30T08:59:21Z
---
# S-1049 flai's free text in LogText, action notices, and agent reasons links every artifact ID it names

## Goal

The three shared renderers of flai's free text link every artifact ID they draw, so one change covers each of their callers. `LogText.svelte` draws statuses, whys, errors, recommendations, inbox details, activity summaries, and agent stream lines in 22 files. `DismissibleNotice.svelte` draws the board's and the ADR page's action notices, such as `S-nnnn → review` and `ADR-nnnn accepted`. `reasonParts` in `lib/activity.ts` draws agent reasons and links only `S-` IDs today.

This is the shared half of table A of E-0044's inventory.

## Acceptance criteria

- [x] `LogText.svelte` links every ID in its text through S-1048's module, beside the log paths it links today. A log path that holds an ID stays one log link.
- [x] `DismissibleNotice.svelte` links every ID in its text, with or without `links`. Repository files and log paths keep their own links, and local times are still rendered.
- [x] `reasonParts` links every kind of ID, not only `S-`, through the module's split, and keeps its log paths and `/settings/<slug>` links. `StoryAgent.svelte` and `HostAgentNotice.svelte` draw the new parts.
- [x] Component tests show an ID of each of three kinds linked in `LogText` and `DismissibleNotice`, and a reason with a `TH-` and an `ADR-` ID linked. The examples files of `LogText` and `DismissibleNotice` gain an example with IDs.
- [x] `design/system/flaiover-dashboard.md` gains one paragraph, `Free text`, under `### Links to artifact IDs`, naming the three renderers.

## Tasks
- T-4460 LogText and DismissibleNotice link every artifact ID in their text
- T-4461 reasonParts links every kind of artifact ID, and StoryAgent and HostAgentNotice draw its parts
- T-4462 The dashboard design says which free text renderers link artifact IDs
- T-4695 splitIds finds whether an ID sits in a path in time linear in the text's length

## Notes

The epic's proposed story 2, split in two: this story changes the shared renderers, and the next one turns the remaining plain places of table A over to them.

### Planning

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `LogText.svelte`, `DismissibleNotice.svelte`, their tests, and their examples files | Declared. Criteria 1, 2, and 4. Layout: both split text with `splitLogPaths`, and `DismissibleNotice` also with `linkSegments` and `localTimes`. |
| `lib/activity.ts` and its test | Declared. Criterion 3. Layout: `reasonParts` and its `S-` split in `textParts` live there. |
| `StoryAgent.svelte`, `HostAgentNotice.svelte`, and their tests | Declared. Criterion 3: the only two callers of `reasonParts`; each draws an ID part as `/items/[id]` today, which is wrong for a `TH-` or an `ADR-`. |
| `design/system/flaiover-dashboard.md` | Declared. Criterion 5. Its own paragraph under S-1048's section, so the stories of the epic do not rewrite one another's lines. |

Not taken from co-change: `docs/users/flaiover.md` (65%), since S-1048 writes the one user guide paragraph for the epic; `design/system/flai-cli.md` (33%), `docs/users/flai.md` (31%), `docs/operators/index.md` (23%), and the other flai, workflow, and template files `flai touches suggest` lists, since no flai behaviour or setting changes; `routes/items/[id]/+page.svelte` and `routes/board/+page.svelte` (7% each) and `Review.svelte` (4%), which call these renderers and need no change here. No folder touch.

Revisited by planner-S-1049 on 2026-12-29, against main at `ba366f8ac`. All 13 touches exist. What the code says about the plan:

- `LogText` and `DismissibleNotice` are used 57 times, `LogText` in 22 files and `DismissibleNotice` in 6. None of those uses sits inside a link, a button, a label, or a summary in its file's markup, so the new links nest in nothing.
- `DismissibleNotice` runs `localTimes` before `linkSegments`. The ID split fits last, on the plain runs both leave, since a local time holds nothing that looks like an ID.
- `linkSegments` gives a file the editor cannot open, such as one under `wip/threads`, back as plain text. An ID in that path must stay part of it, which S-1048's `splitIds` does.
- `reasonParts` links an `S-` ID inside a repository path today. With `splitIds` that ID stays part of the path.
- `StoryAgent.svelte` and `HostAgentNotice.svelte` are still the only callers of `reasonParts`, on main and on the branches of S-1014, S-1067, S-1071, S-1073, and S-1078. Each draws every reason through one `linked` snippet, so T-4461 changes that snippet alone. S-1071, in the validating lane, changes other lines of `StoryAgent.svelte` and keeps the snippet.
- `lib/activity.ts` keeps its `storyID` regex: `holdWaitsFor`, which `BoardCard`'s hold line reads, and `waitingReasons` use it.
- `StoryAgent` and `HostAgentNotice` have no examples file and their props do not change, so none is added.

Tasks and layers: T-4460, then T-4461, then T-4462. T-4460 and T-4461 share no path, but both change flaiover, whose vitest and svelte-check tiers run over the whole project, so T-4461 waits for T-4460 (D-0732, cited by the orchestrator on TH-1596). T-4462 describes both.

`after`: S-1048. This story reads its `lib/idlinks.ts` (`splitIds`, `idHref`) and its `IdLink.svelte`, neither of which is on main yet. `flai check` warns `wip.after-hub` on S-1048; this story is one that needs its change, so the `after` stays.

Figures:

- Forecast 45m, raised from `flai forecast`'s 38m (124 s per unit over size 18). Each renderer already layers two or three splits, and the ID split has to sit among them without breaking a log path, a file link, or a time. The last twelve done flaiover-only stories of four to six criteria and eight to twenty touches took 10m to 80m of agent time, 39m at the median, so 45m is near what such stories take.
- Delivery 2026-12-30T10:22Z: flai's 10:14Z for 38m, moved by the added 7m at flai's own pace. flai moves it with the pull order.
- Cost of delay: none yet. `flai cod` refuses it while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where the orchestrator's recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The value is written once it is set.
- 2026-12-30T08:59:59Z: moved to validate: approved by alex at 2026-12-30T08:59:53Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
