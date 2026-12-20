---
id: S-1021
type: story
nature: feature
title: A block of a template upgrade is restored, its erasure approved, or its merge discussed with the merger, through flai upgrade block and an upgrade.block host method
status: done
parent: E-0042
owner: alex
created: 2026-12-19T19:39:33Z
updated: 2026-12-20T07:24:55Z
transitions:
  - to: ready
    at: 2026-12-19T19:53:27Z
    by: alex
  - to: in-progress
    at: 2026-12-20T04:56:31Z
    by: agent-S-1021
  - to: review
    at: 2026-12-20T07:21:45Z
    by: agent-S-1021
  - to: validating
    at: 2026-12-20T07:24:04Z
    by: flai
  - to: done
    at: 2026-12-20T07:24:55Z
    by: orchestrator
tags: [cli, template, agents]
topics: [template, cli, go, strategic-agents]
touches: [flai/internal/upgrade/blocks.go, flai/internal/upgrade/blocks_test.go, flai/cmd/upgrade_block.go, flai/cmd/upgrade_block_test.go, template/root/design/workflows/roles/merger.md, design/workflows/roles/merger.md, flai/internal/roles/baseline/merger.md, template/CHANGELOG.md, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/hostapi/upgrade.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/serve/upgradehost.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, design/system/strategic-agents.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, flai/cmd/upgrade_diff.go, flai/cmd/upgrade_resolve_test.go, flai/internal/upgrade/approve.go, flai/internal/upgrade/resolve.go, flai/internal/upgrade/resolve_test.go, flai/internal/upgrade/session.go, flai/cmd/upgrade.go, flai/cmd/upgrade_resolve.go, flai/cmd/upgrade_session.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/serve/upgradewatch.go, flai/internal/serve/upgradewatch_test.go, flaiover/src/lib/events.test.ts, flaiover/src/lib/events.ts, design/system/flaiover-dashboard.md, design/system/template.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md]
after: [S-1015, S-1018, S-1019]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 8729
  priced_by: harness
  turns:
    - day: 2026-12-20
      ceremony: 2
      work: 58
  subagents:
    - type: general-purpose
      runs: 5
      calls: 188
      cost: 10.1267
      last: 2026-12-20T06:58:14Z
  models:
    - model: claude-opus-5-5
      input: 528
      output: 190636
      cache_read: 34285883
      cache_write: 1698771
      cost: 20.1946
  strategic:
    - kind: orchestrator
      seconds: 85
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 28
          output: 175
          cache_read: 951383
          cache_write: 169693
          cost: 0.4139
        - model: claude-sonnet-5-5
          input: 6
          output: 46
          cache_read: 48836
          cache_write: 46525
          cost: 0.0807
cost_of_delay:
  value: 81.82
  by: planner-E-0042
  at: 2026-12-19T19:48:42Z
forecast:
  duration: 1h30m
  delivery: 2026-12-20T05:39:00Z
  basis: "Its own forecast of 1h30m; 2nd in the pull order with an in-progress limit of 2, behind S-1014 and S-1020."
  by: flai
  at: 2026-12-20T03:57:54Z
finalized:
  by: alex
  at: 2026-12-19T19:53:06Z
---
# S-1021 A block of a template upgrade is restored, its erasure approved, or its merge discussed with the merger, through flai upgrade block and an upgrade.block host method

## Goal

The operator and the merger settle together each block a template upgrade could not settle alone, or that drops lines: the operator restores the original text, approves the erasure, or asks the merger to discuss the merge, and the merger answers and rewrites the block until the operator is satisfied. Each settled block is recorded as settled, and its lines show gold.

## Acceptance criteria

- [x] `flai upgrade block <path> <block> --restore` writes the block back as the project had it (for a dropped project line) or as the template has it (for a dropped template line or a conflict, as S-1015's ADR says), and marks the block settled
- [x] `flai upgrade block <path> <block> --approve` keeps the block as it is on disk and marks it settled, recording that the operator approved the erasure or the merge
- [x] `flai upgrade block <path> <block> --say "<text>"` adds the operator's entry to the block's conversation, kept where the ADR says, and `flai serve` starts or resumes the merger on it
- [x] The merger answers each entry in the block's conversation, rewrites the block in the worktree when the operator asks for it, and records its reply; its role file says how, in its copies alike byte for byte (D-0433)
- [x] A host write, `upgrade.block`, under the template upgrade host action, runs the same three actions; `upgrade.file` answers each block's conversation; and `flai serve` notifies the dashboard on each entry and each settled block
- [x] A settled block counts in the settled class in `flai upgrade status` and `upgrade.file`, so its lines show gold
- [x] Tests cover each action, a conversation of two entries, the host write's refusal with its host action off, and the notification
- [x] `docs/users/flai.md` gains a subsection, `Settling a block`, under `Upgrade to a newer template`; `design/system/strategic-agents.md`'s section on the merger says how it answers a block; `design/system/flai-cli.md`'s `flai hostapi` row names `upgrade.block`; and the reference is regenerated

## Tasks
- T-4335 A session restores a block, approves it as it is, or adds an entry to its conversation, and counts a settled block apart
- T-4336 flai upgrade block restores, approves, or says something on a block from the shell
- T-4337 The merger answers each entry in a block's conversation, and flai serve resumes it on one
- T-4338 The host write upgrade.block runs a block's actions, and upgrade.file answers its conversation
- T-4339 The user guide and the strategic agents design describe settling a block

## Notes

- `upgrade.block` joins the method lists D-0612 names: `REQUIRED_METHODS` and `METHOD_RELEASES` in `flaiover/src/lib/server/agent.ts`, `guardreads_test.go`, and `writes_test.go`.
- The page's collapsible blocks and their buttons are a story of their own, which builds on this one.

### Planning

- Touches, all files:
  - `flai/internal/upgrade/blocks.go`, `flai/cmd/upgrade_block.go`, and their tests: layout.
  - The three `merger.md` copies and `template/CHANGELOG.md`: design (criterion 4, D-0433).
  - `flai/internal/serve/merger.go` and its test: S-1018's launcher, which now resumes on an entry.
  - `flai/internal/hostapi/upgrade.go` and its test, `writes_test.go`, `guardreads_test.go`, `flaiover/src/lib/server/agent.ts`, `design/system/flai-cli.md`, and `flai/internal/serve/upgradehost.go`: D-0612, and S-1019's files the write joins.
  - `docs/users/flai.md` and `design/system/strategic-agents.md`: design (criterion 8). `docs/users/flai-reference.md` and `docs/operators/settings.md` (19%): generated.
  - Left out: `docs/operators/index.md` (16%), since turning on the host action is S-1018's; `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md` (11%, 10%), which are S-1022's; `flai/cmd/serve_actions.go` (4% to 5%), since no host action is added.
- `after`: S-1015, whose ADR fixes the block actions and where a block's conversation is kept; S-1018, whose role file and launcher this story extends; and S-1019, whose `upgrade.go` and `upgradehost.go` this story widens with `upgrade.block`.
- Tasks: layer 1 T-4335 (the actions); layer 2 T-4336 (the command), T-4337 (the merger's replies), and T-4338 (the host write), apart in files and run together; layer 3 T-4339 (the documents).
- Documents: `Settling a block` in `docs/users/flai.md` is this story's subsection; the merger's section in `strategic-agents.md` is S-1018's, and this story adds a paragraph to it.
- Forecast 1h30m, over the 58m `flai forecast` gives for size 29. It reaches four areas, the session, the command, the merger's resume rule, and the host API, a task each; S-0954's host methods alone took 1h25m. The delivery is the 22:17 `flai forecast` plays out, moved by the 32m added.
- Cost of delay 81.82 USD a week: `flai cod`'s share of E-0042's 500 USD a week by its 1h30m of 9h10m. Kept as given.
- 2026-12-20T07:24:04Z: moved to validating: approved by orchestrator at 2026-12-20T07:23:10Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: a1e5276d46e99d3ff7456793365c4d088b5f3e3c
- Lane: S-1021-20261220T072405Z
- Enqueued verified: a1e5276d46e99d3ff7456793365c4d088b5f3e3c
- At: 2026-12-20T07:24:55Z

Verdict: pass, every criterion met at a1e5276; flai verify S-1021 --last passed every step
- 1: flai/internal/upgrade/blocks.go, flai/cmd/upgrade_block.go, flai/internal/upgrade/blocks_test.go, flai/cmd/upgrade_block_test.go
- 2: flai/internal/upgrade/blocks.go, flai/internal/upgrade/approve.go, flai/cmd/upgrade_block.go, flai/internal/upgrade/blocks_test.go
- 3: flai/internal/upgrade/blocks.go, flai/internal/serve/merger.go, flai/internal/serve/upgradewatch.go, flai/internal/serve/merger_test.go
- 4: template/root/design/workflows/roles/merger.md, design/workflows/roles/merger.md, flai/internal/roles/baseline/merger.md, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, template/CHANGELOG.md
- 5: flai/internal/hostapi/upgrade.go, flai/internal/hostapi/writes_actions.go, flai/internal/serve/upgradewatch.go, flaiover/src/lib/events.ts, flaiover/src/lib/server/agent.ts, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_test.go
- 6: flai/internal/upgrade/resolve.go, flai/internal/upgrade/session.go, flai/cmd/upgrade_diff.go, flai/internal/upgrade/resolve_test.go
- 7: flai/internal/upgrade/blocks_test.go, flai/cmd/upgrade_block_test.go, flai/internal/hostapi/upgrade_test.go, flai/internal/serve/merger_test.go, flai/internal/serve/upgradewatch_test.go, flai/internal/hostapi/writes_test.go
- 8: docs/users/flai.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai-reference.md, docs/operators/settings.md
