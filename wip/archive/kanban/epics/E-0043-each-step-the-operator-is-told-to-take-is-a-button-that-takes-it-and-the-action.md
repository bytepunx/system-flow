---
id: E-0043
type: epic
nature: improvement
title: Each step the operator is told to take is a button that takes it, and the action it starts shows while it runs
status: done
owner: alex
created: 2026-12-23T03:40:07Z
updated: 2026-12-30T00:24:59Z
transitions:
  - to: ready
    at: 2026-12-23T04:24:59Z
    by: alex
  - to: in-progress
    at: 2026-12-23T04:26:29Z
    by: agent-S-1030
  - to: review
    at: 2026-12-30T00:06:33Z
    by: flai
  - to: validate
    at: 2026-12-30T00:06:33Z
    by: flai
  - to: done
    at: 2026-12-30T00:24:59Z
    by: orchestrator
tags: [dashboard, cli]
topics: [dashboard]
touches: [flaiover/src, flai/internal/hostapi, flai/internal/serve, flai/cmd, design/adrs, design/system/flaiover-dashboard.md, docs/operators/index.md]
usage:
  source: sum
  seconds: 204053
  priced_by: harness
  turns:
    - day: 2026-12-23
      ceremony: 5
      hand_edits: 1
      work: 53
    - day: 2026-12-24
      ceremony: 66
      hand_edits: 2
      work: 1510
    - day: 2026-12-25
      ceremony: 52
      test_runs: 3
      hand_edits: 3
      work: 995
    - day: 2026-12-26
      ceremony: 1
      work: 38
    - day: 2026-12-28
      ceremony: 10
      test_runs: 1
      work: 221
    - day: 2026-12-29
      ceremony: 9
      test_runs: 41
      work: 471
  subagents:
    - type: explorer
      runs: 8
      calls: 138
      cost: 1.4696
      last: 2026-12-25T06:26:40Z
    - type: fork
      runs: 6
      calls: 157
      cost: 12.2863
      last: 2026-12-24T05:43:12Z
    - type: general-purpose
      runs: 96
      calls: 3803
      cost: 190.4948
      last: 2026-12-29T08:47:02Z
    - type: verifier
      runs: 11
      calls: 132
      cost: 6.545
      last: 2026-12-29T23:07:07Z
  models:
    - model: claude-haiku-5-5
      input: 292
      output: 260403
      cache_read: 13435159
      cache_write: 1215002
      cost: 1.4696
    - model: claude-opus-5-5
      input: 64574
      output: 4155122
      cache_read: 1021559623
      cache_write: 34535238
      cost: 504.2731
    - model: claude-opus-5-6
      input: 12728
      output: 410756
      cache_read: 88368208
      cache_write: 4283842
      cost: 57.3499
    - model: claude-sonnet-5-6
      input: 286
      output: 145647
      cache_read: 13587608
      cache_write: 1491690
      cost: 6.545
  strategic:
    - kind: planner
      seconds: 14314
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 226
          output: 120496
          cache_read: 14143448
          cache_write: 410612
          cost: 1.0705
        - model: claude-opus-5-5
          input: 1768
          output: 592924
          cache_read: 173030608
          cache_write: 2840010
          cost: 69.0075
        - model: claude-opus-5-6
          input: 148
          output: 106177
          cache_read: 17631637
          cache_write: 1331914
          cost: 16.3057
    - kind: orchestrator
      seconds: 6645
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 50
          output: 202
          cache_read: 1421452
          cache_write: 98658
          cost: 0.1085
        - model: claude-opus-5-5
          input: 915
          output: 6381
          cache_read: 31165157
          cache_write: 3790400
          cost: 13.194
        - model: claude-opus-5-6
          input: 472
          output: 2879
          cache_read: 20272759
          cache_write: 3118475
          cost: 26.912
        - model: claude-sonnet-5-6
          input: 326
          output: 1699
          cache_read: 13135483
          cache_write: 2184147
          cost: 8.4537
---
# E-0043 Each step the operator is told to take is a button that takes it, and the action it starts shows while it runs

## Outcome

Wherever the dashboard shows the operator something to do, such as rebase, settle a conflict, deploy, run the checks or a test tier, make an image, upgrade flai, accept again, or turn on a host action, it shows a button that does it. The text no longer names a command to run on the host. Each button starts the action through the host API, and the operator can follow it to its end from where they clicked: an indicator that the existing mechanisms already give, or a new one.

The operator asked for this on 2026-12-22, through the assistant. It refines [ADR-0385](../../../design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md). That ADR records each trip to a shell as friction. This epic removes the trips that a message causes when it names a command and the dashboard could run it instead.

When this epic is done:

1. **A message can carry actions.** A thread entry flai writes, a send-back, a refusal the host API returns, and a page's notice each carry their steps as structured actions as well as words. Each action has a host API method, its parameters, a label, and the host action it needs. The dashboard draws each one as a button. The words still describe what happened, but no longer give a command for the operator to type.
2. **Every place in the inventory below is settled.** It gets a button, or its row in the operators guide's [What you still do in a shell](../../../docs/operators/index.md#what-you-still-do-in-a-shell) names the document that keeps it there, as ADR-0385 § 5 requires.
3. **Every action can be followed.** A button for an action that already has a status keeps it: the job events and card indicators of ADR-0357, the Rebase and resolve job that `resolve.status` reports (S-0804), the image job on the Images page, a story agent's dots (ADR-0340), the host and dashboard upgrade on the Host page, the merge queue and the validating lane. An action that has none gets one. After the click, the button turns into its running state, with a link to where the run shows, and then shows its outcome.
4. **Nothing protective moves.** A step that a document keeps in a shell stays there and keeps its text: turning on `settings`, `auto-approve`, and `auto-upgrade`, root-only steps, and logins ([ADR-0039](../../../design/adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md), [ADR-0086](../../../design/adrs/0086-flai-serve-gives-a-claude-code-agent-flai-s-permission-prompt-as-its-permission.md), [ADR-0158](../../../design/adrs/0158-flai-serve-checks-each-served-project-for-a-newer-flai-release-every-minute.md), [ADR-0267](../../../design/adrs/0267-flai-host-does-not-restart-a-dashboard-whose-published-port-another-process.md)). A button is drawn only while the host action its method needs is on. Otherwise the dashboard says which host action is off, with a button to turn it on while `settings` is on.
5. **Agents keep their words.** Threads and send-backs that a story's agent acts on still name the commands the agent runs. The structured actions sit beside those words for the operator. They do not replace them.

## Stories
- S-1030 An ADR decides the shape of an action a message carries and how the dashboard follows it, and settles where each step in E-0043's inventory lands
- S-1031 A thread entry flai writes carries its steps as actions beside its words, and the host API serves each with the status that follows it
- S-1032 The dashboard draws a message's actions as buttons that run their step and follow it to its outcome, on threads, the review page, and the inbox
- S-1033 Threads flai writes about deploys, checks, test tiers, images, and flai upgrades carry their steps as actions in place of commands to type
- S-1034 Threads flai writes about the merge queue, the lane, curation, strategic agents, the forge, and close-outs carry their steps as actions in place of commands to type
- S-1035 A refusal the host API returns carries its steps as actions, and one it could only explain on the host carries the command's own output
- S-1036 Every dashboard page that shows a refusal draws its actions as buttons: Turn on, Accept again, Upgrade flai, and Reload
- S-1037 Each page notice that says a host action is off is one component with a Turn on button, in place of flai serve enable to type
- S-1038 Each page notice that says this flai cannot do something yet is one component with an Upgrade flai button that follows the upgrade
- S-1039 The operator clears a budget or login hold from its thread and the budget banner, through a host API method, in place of flai serve budget clear
- S-1040 The operator moves or clears the host-wide checks from their thread and the settings page, through host API methods, in place of flai serve checks move and clear
- S-1041 The operator sets where reminders go from a settings page and the starved-board thread, through a host API method, in place of flai serve notify set
- S-1042 The operator pushes a story's branch to the forge from its thread and its review page, through a host API method, in place of flai forge push
- S-1043 The operator opens a story's missing narrative from its thread and its item page, through a host API method, in place of flai stream open
- S-1044 The operator back-fills agent usage from the charts page, through a host API method, in place of flai serve agent usage --all --write
- S-1045 The operator starts a project's design system from the design page, through a host API method, in place of flai design init
- S-1046 The operator sets aside the main checkout's uncommitted changes that hold a landing or a publish, from the hold's thread and the merge queue, through a host API method
- S-1047 A test in flai and one in flaiover fail on a command written for the operator to type that has no action and no row in the operators guide's shell list
- S-1056 A refusal flai serve gives when it cannot start, restart, or commit an agent carries its steps as actions, in place of commands to type
- S-1057 flai serve puts a container story's worktree pointers right itself before its close-out starts, in place of telling the operator to run git worktree repair
- S-1058 E-0043's inventory misses places that tell the operator or an agent to type a command
- S-1059 The operators guide's shell list names E-0043 stories with 'Gap until S-nnnn', a forward reference the documentation convention bans
- S-1060 design/system/flai-cli.md describes flai/internal/actions, run.status, and the run notification as if they exist
- S-1071 A refusal written in Go carries only actions, so a step kept in a shell cannot carry the operators guide's reason and section
- S-1072 The launcher's waiting text is one string, so the step it names for a story, such as Retry, cannot be drawn as a button
- S-1073 StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action

## Notes

### Inventory found on 2026-12-22

The assistant compiled this list by searching `flaiover/src` and the operator-facing strings in `flai/`. The first story checks it and completes it. *Existing* means the host API already has the method, and the dashboard already shows its status somewhere.

#### A. Threads and send-backs flai writes for the operator

| Where | What it tells the operator to do | Existing method and status |
|-------|----------------------------------|----------------------------|
| `flai/cmd/accept.go` (send-back, about lines 993–1104), `flai/internal/serve/resolvejob.go` (about 320–622), `statejob.go` (about 866) | Rebase: in the worktree, `git add`, `flai stream sync`, `git rebase --abort`, close out again, move to review | `accept.resolve` with `resolve.status` (Rebase and resolve, S-0804); the `/merge/<id>` page for conflicts (`merge.*`); `agent.restart` |
| `flai/internal/serve/kluster.go` (about 1321, 1331, 1562, 1936) | Deploy first with `flai kluster deploy`, run `flai kluster up`, read `flai kluster deployments` | `kluster.deploy`, `checks.run`, `kluster.up`; the deploy and checks indicators and live log of ADR-0357 |
| `flai/internal/serve/tier_schedule.go` (about 394) | Run `flai test <tier>` | `test.run`; Ops › Tests |
| `flai/internal/serve/imagejob.go` (118, 120), `container.go` (188, 338, 340), `flai/cmd/image.go` | Run `flai image ensure` | `images.ensure`; ImageJob on Ops › Images |
| `flai/internal/serve/upgrade.go` (about 689) | Upgrade in a shell with `flai host upgrade --version` | `host.upgrade`; Host page |
| `flai/internal/serve/mergequeue.go` (about 380, 852–867) | `flai queue resume`, `flai host upgrade`, `flai release --pending`, `flai check` | `queue.hold`, `host.upgrade`, `publish.run`; MergeQueue |
| `flai/internal/serve/curate.go` (about 366) | Run `flai curate` | `curate.run`; curator page |
| `flai/internal/serve/forge.go` (223, 286) | `flai serve enable forge`, `flai forge push`, `flai accept` | `settings.action`, `accept.run`; no method yet for `forge push` |
| `flai/internal/serve/checks_thread.go` (about 197) | `flai serve checks move --to`, `flai serve checks clear` | None (I-0487) |
| `flai/internal/serve/budget_thread.go` (about 301) | `flai serve budget clear` | None (I-0483) |
| `flai/internal/serve/starved.go` (about 314) | `flai serve notify set` | None (I-0482) |
| `flai/internal/serve/lane_land.go` (about 370) | Clean the main checkout so that the landing can go on | None (I-0490) |
| `flai/internal/serve/verifyjob.go` (428, 626), `resolvejob.go` (60, 193) | `flai stream open`, `flai story start`, `flai verify --record-issues`, `flai stream sync`, `flai check` | `story.start`, `verify.run`; none for `stream open` |
| `flai/internal/serve/verifyjob_container.go` (about 348) | `git worktree repair` | None |
| `flai/internal/serve/agents_start.go` (130), `assistant.go` (145) | `flai mcp start` | Perhaps `host.process`; to be confirmed |

#### B. Refusals flai returns, which the dashboard shows as they come

| Where | What it says | Existing method |
|-------|--------------|-----------------|
| `flai/cmd/accept.go` (1165, 1190, 1304, 1434), `accept_remote.go` (184, 257), `accept_markdown.go` (329) | Fix that, then run `flai accept <id>` again | `accept.run` (an **Accept again** button) |
| `flai/cmd/accept_resolve.go` (113, 137) | Accept it with `flai accept`; upgrade with `flai self-upgrade` | `accept.run`, `host.upgrade` |
| `flai/internal/hostapi/writes_describe.go` (419, 455, 464) | Run `flai test --json` or `flai verify --json` on the host to see why | Show the command's stderr in place of the command |
| `flai/internal/hostapi/writes_host.go` (529) | Run `flai kluster status` | `kluster.status` |

#### C. Notices on dashboard pages

| Where in `flaiover/src` | What it says | Existing method |
|-------------------------|--------------|-----------------|
| `routes/merge/[id]`, `routes/template-upgrade`, `routes/ops/tests`, `routes/assistant` (84), `routes/api/assistant/prompt`, `routes/design/components` (72, 490), `lib/components/Review.svelte` (1738) | "Or on the host, in the project, run `flai serve enable <action>`" | `settings.action` (a **Turn on** button while `settings` is on) |
| About 15 pages: "This flai cannot … yet; upgrade flai on the host", `routes/charts/[kind]`, `routes/api/design/tokens`, `routes/api/components/examples` | Upgrade flai on the host | `host.upgrade` (an **Upgrade flai** button that follows the upgrade) |
| `routes/api/items/[id]/accept/+server.ts` (53) | Reload the board, or run `flai board` there | A **Reload** button |
| `routes/charts/[kind]` (344, 377) | `flai serve agent usage --all --write`; `flai edit <story> --forecast-duration` | `item.edit` for the forecast; none for usage |
| `routes/design` (456) | `flai design init` | None |
| `routes/_ready`, `lib/components/ProjectSwitcher.svelte`, `routes/login`, `routes/mcp`, `routes/ops/klusters` (install the tools), the Host page's port held | `flai dashboard`, `flai serve start`, `flai dashboard token`, install the tools, `sudo kill` | Stay in the shell, for the reasons in the operators guide |

### Proposed stories

The stories go in this order. Each one leaves every other place as it is.

1. **Research and ADR.** Check and complete the inventory, and add the line of each place. Decide the shape of a structured action: on a thread entry, a send-back, a host API refusal, and a page notice. Decide how the dashboard follows each action, through the existing status, or a new one for actions that have none, such as a generic job record for any action the host API starts. Settle the place of each row with the operator, and update the operators guide's list.
2. **Actions on threads and send-backs.** flai writes structured actions beside the words. The dashboard's thread view, the review page, and the inbox draw them as buttons that follow their status. The rows in A that already have a method come first: rebase and resolve, deploy and checks, test tier, image, upgrade, merge queue, and curate.
3. **Actions on refusals.** The host API's error carries actions, and every page that shows a refusal draws them: Accept again, Turn on `<action>`, Upgrade flai, Reload. Close the "to see why" cases by returning the command's stderr.
4. **Page notices.** Replace each "run … on the host" and "upgrade flai on the host" notice in C with its button. Do this through one component, so that a new page cannot add the text back.
5. **New host API methods, one story each.** Methods for the rows that have none: clear a budget or login hold (I-0483), move or clear the checks (I-0487), set the reminder channel (I-0482), forge push, open a stream, back-fill usage, design init, and put the main checkout right (I-0490). Each gets its button and its status. Each closes its issue where it has one.
6. **A guard against regression.** A `flai check` rule, or a dashboard test, finds a command written in operator-facing text that has no action and no reason in the operators guide.

### Not in this epic

- The settings that have no page (I-0484, I-0485, I-0486, I-0489). A page of settings is not a step the operator is told to take.
- The steps ADR-0385 § 5 keeps in a shell.
- 2026-12-23T04:24:59Z: moved to ready: follows S-1030, which moved to ready
- 2026-12-23T04:26:29Z: moved to in-progress: follows S-1030, which moved to in-progress
- 2026-12-30T00:06:33Z: moved to review: follows S-1073, which moved to validate
- 2026-12-30T00:06:33Z: moved to validate: follows S-1073, which moved to validate
- 2026-12-30T00:24:59Z: moved to done: follows S-1073, which moved to done
