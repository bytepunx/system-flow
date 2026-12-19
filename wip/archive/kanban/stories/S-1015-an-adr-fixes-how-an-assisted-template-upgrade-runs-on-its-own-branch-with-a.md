---
id: S-1015
type: story
nature: feature
title: An ADR fixes how an assisted template upgrade runs on its own branch, with a merge agent and a review page, and settles its choices with the operator
status: done
parent: E-0042
owner: alex
created: 2026-12-19T19:38:00Z
updated: 2026-12-19T20:54:52Z
transitions:
  - to: ready
    at: 2026-12-19T19:52:51Z
    by: alex
  - to: in-progress
    at: 2026-12-19T19:52:59Z
    by: agent-S-1015
  - to: review
    at: 2026-12-19T20:52:30Z
    by: agent-S-1015
  - to: validating
    at: 2026-12-19T20:54:12Z
    by: flai
  - to: done
    at: 2026-12-19T20:54:52Z
    by: orchestrator
blocked:
  - from: 2026-12-19T19:58:04Z
    until: 2026-12-19T20:50:13Z
    reason: awaiting the operator on TH-1553
tags: [cli, dashboard, template]
topics: [template, cli, dashboard]
touches: [design/adrs/README.md, design/system/template.md, design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 443
  priced_by: harness
  turns:
    - day: 2026-12-19
      ceremony: 2
      work: 37
  models:
    - model: claude-opus-5-5
      input: 88
      output: 33074
      cache_read: 10160702
      cache_write: 330564
      cost: 5.3385
  strategic:
    - kind: orchestrator
      seconds: 176
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 55
          output: 402
          cache_read: 2058124
          cache_write: 244203
          cost: 0.8481
        - model: claude-sonnet-5-5
          input: 4
          output: 40
          cache_read: 14243
          cache_write: 36518
          cost: 0.0429
cost_of_delay:
  value: 40.91
  by: planner-E-0042
  at: 2026-12-19T19:47:12Z
forecast:
  duration: 45m
  delivery: 2026-12-20T12:36:00Z
  basis: An ADR settling seven choices across the CLI, a new role, and a page, with a wait on the operator, as S-0997's ADR, forecast 45m, over flai's 21m from only 6 medium-band stories.
  by: planner-E-0042
  at: 2026-12-19T19:47:12Z
finalized:
  by: alex
  at: 2026-12-19T19:52:48Z
---
# S-1015 An ADR fixes how an assisted template upgrade runs on its own branch, with a merge agent and a review page, and settles its choices with the operator

## Goal

Before any code is written for E-0042, one accepted ADR settles how an assisted template upgrade runs, so that every later story builds to one design: the upgrade's own branch and worktree, the three versions each file is compared across, the classes a line falls in and the colour each shows, the merge agent that layers the project's changes over the new template, where per-file approvals and per-block decisions are kept, how the operator and the agent discuss a block, and how the finished upgrade lands on main.

## Acceptance criteria

- [x] An accepted ADR names the upgrade's branch and worktree, how they are made from main, and that the template is applied there as `flai upgrade --replace-all` applies it, so main is untouched until the operator finishes the upgrade
- [x] It fixes the merge base: the template rendered at the version and variables `system-flow.lock.yaml` records, and what an upgrade does when no base can be rendered (no lock, a local template directory, a ref gone from the remote)
- [x] It fixes the line classes with their colours and icons: unchanged template lines (contrast blue), the project's lines (green), project lines the merge drops (deep pink), template lines the merge drops (red), conflicting sections awaiting the operator (orange), and settled lines or blocks (gold)
- [x] It names the merge agent: a built-in role file in ADR-0207's format, the host action it runs behind, what starts it, what it may write (the upgrade's worktree and the session's state only), and the commands it uses to record a block's resolution and answer the operator
- [x] It fixes where a session's state is kept, each file's status (pending or approved) and each block's decision and conversation, and that a file is approved as it is on disk in the upgrade's worktree
- [x] It fixes the block actions the page offers, restore the original, approve the erasure, and discuss the merge, and what each does to the file and the state
- [x] It fixes how a session ends: once every file is approved, one by one or all at once, flai commits on the upgrade branch and lands it on main with one commit whose message summarises the upgrade (the versions from and to, and the files added, merged, replaced, removed, and settled by hand); and how a session is abandoned
- [x] It names the CLI commands and host API methods the later stories of E-0042 build, so that the shell, the assistant, and the dashboard drive one session
- [x] Each choice in this story's Notes is settled with the operator on a thread on this story, and the ADR records the answer and the alternatives
- [x] `design/system/template.md` gains a section, `An assisted upgrade`, that states the flow in one paragraph and links the ADR

## Tasks
- T-4311 Write the ADR, proposed, that fixes how an assisted template upgrade runs
- T-4312 Settle the ADR's choices with the operator and accept it
- T-4315 The template design gains An assisted upgrade, linking the accepted ADR

## Notes

Choices for the operator, each with the recommendation first:

1. The merge agent: a new built-in role, `merger`, that `flai serve` starts on a session behind a new host action, `template-upgrade` (recommended); or a story made from a formula whose story agent merges, which needs no new role but puts the upgrade on the board and its review on the story review page.
2. A session's state: kept under `.flai-cache/upgrade/` in the main checkout and never committed (recommended); or committed on the upgrade branch as a file the finishing commit removes.
3. A block's discussion: a conversation kept with the session's state, which the merger answers through flai (recommended); or a thread with a new anchor of path and line range, which the thread anchor in `flai/internal/threads/threads.go` (path and heading only) would have to widen, and which anchors on main's files, not the branch's.
4. The epic names deep pink and red both for deleted lines. Recommended reading: deep pink for a line of the project's that the merge drops, red for a line of the template's that the merge drops. Both should be rare, and each opens a block.
5. Landing on main: a merge commit, `--no-ff`, whose message is the summary, so the branch's own commits stay readable (recommended); or one squashed commit.
6. No base to compare against: every line that differs from the new template is orange and opens a block (recommended); or the session refuses to start and says to run `flai upgrade --relock` first.
7. Names: `flai upgrade` keeps its flags, and the session commands are its subcommands, `start`, `status`, `diff`, `approve`, `resolve`, `finish`, and `abandon` (recommended); the host methods are `upgrade.*`. "Upgrade" also names `flai self-upgrade`, `flai host upgrade`, the auto-upgrade, and the dashboard's Updates page: the ADR keeps "template upgrade" apart from them in every name the operator sees.

Related: I-0487 records that a template upgrade runs only in a shell, and that the assistant's guard refuses `flai upgrade`. ADR-0015 (the lock) rejected a three-way merge because the old template and variables were not kept; the lock has recorded the variables since S-0185, so the ADR revisits that.

### Planning

- Touches, all files:
  - `design/adrs/README.md`: co-change. `flai adr new` and `flai adr accept` write the index again. The ADR file takes the number `flai adr new` gives it when the story runs, so no task names it, and no folder touch on `design/adrs` is kept.
  - `design/system/template.md`: design (criterion 10).
  - Left out from `flai touches suggest`: `design/system/flai-cli.md` (23%), `docs/users/flai.md` (21%), and the other designs and guides. They describe what is built, and the stories that build it change them.
- No `after`: the story reads no other story's output.
- Tasks: T-4311 (the ADR, proposed), then T-4312 (the operator's answers and the acceptance), then T-4315 (the design section). One task per layer: each reads the one before.
- Forecast 45m, over the 21m `flai forecast` gives for size 12 (101 s per unit over only 6 stories in the medium band). The ADR settles seven choices across the CLI, a new agent role, and a page, as much as S-0997's ADR, forecast 45m, and T-4312 waits on the operator in the middle. The delivery is the 12:12 `flai forecast` plays out from the pull order, moved by the 24m added.
- Cost of delay 40.91 USD a week: `flai cod`'s share of E-0042's 500 USD a week, the operator's penalty input, by this story's 45m of the epic's 9h10m forecast. Kept as given: the shares follow the forecasts, and the `after` chain, not the value, puts this story first.
- 2026-12-19T20:54:12Z: moved to validating: approved by orchestrator at 2026-12-19T20:53:34Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: a857c612dbc96a5e5f2a5b8d17b9e5d17999117e
- Lane: S-1015-20261219T205413Z
- Enqueued verified: a857c612dbc96a5e5f2a5b8d17b9e5d17999117e
- At: 2026-12-19T20:54:52Z

Verdict: pass at a857c612dbc96a5e5f2a5b8d17b9e5d17999117e
- 1: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md, design/adrs/README.md
- 2: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md
- 3: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md
- 4: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md
- 5: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md
- 6: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md
- 7: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md
- 8: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md
- 9: design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md, design/adrs/README.md
- 10: design/system/template.md
