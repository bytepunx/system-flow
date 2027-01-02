---
id: S-1154
type: story
nature: remediation
title: "flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does"
status: backlog
owner: alex
created: 2027-01-02T08:59:12Z
updated: 2027-01-02T12:28:32Z
transitions: []
tags: [flai, flaiover]
topics: [template, cli, dashboard]
touches: [design/adrs/README.md, design/system/template.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, flai/internal/upgrade/approve.go, flai/internal/upgrade/approve_test.go, flai/internal/upgrade/blocks_test.go, flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, flai/internal/hostapi/upgrade.go, flai/internal/hostapi/upgrade_test.go, docs/users/flai-reference.md, docs/users/flai.md, flaiover/src/lib/upgrade.ts, flaiover/src/routes/template-upgrade/template-upgrade.svelte.test.ts, docs/users/flaiover.md, design/issues/I-0506-flai-upgrade-approve-does-not-record-a-file-s-open-blocks-as-erased-as-adr-0398.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 239
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 24797
          cache_read: 4670444
          cache_write: 335935
          cost: 4.1177
    - kind: orchestrator
      seconds: 100
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 102
          cache_read: 855498
          cache_write: 164997
          cost: 1.2926
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 9
          output: 5800
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:12Z
  value: 12.5
  by: planner-S-1154
  at: 2027-01-02T11:04:24Z
forecast:
  duration: 58m
  delivery: 2027-01-04T05:24:00Z
  basis: "Its own forecast of 58m; 33rd in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129 and S-1151."
  by: flai
  at: 2027-01-02T12:28:32Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:07:17Z
---
# S-1154 flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does

## Goal

This story remediates [I-0506](../../../design/issues/I-0506-flai-upgrade-approve-does-not-record-a-file-s-open-blocks-as-erased-as-adr-0398.md), "flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does", which the analysis in [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0506 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0506 is closed with `flai issue close I-0506 --reason` saying what fixed it

## Tasks
- T-4998 An ADR keeps flai's names for a settled block and says approving a file settles its open blocks, and the design says the same
- T-4999 flai upgrade approve records each open block of a file it approves as approved, and names those blocks
- T-5000 The merge commit of a template upgrade lists under Settled by hand every file with a settled block
- T-5001 The Template upgrade page shows the blocks of an accepted file as approved, and the dashboard's guide says so
- T-5002 I-0506 is closed with what ended it

## Notes

The analyzer found I-0506: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0506. time_lost_per_cycle 5m: 5m per occurrence × 2 occurrences ÷ 1.9 cycles of 168h (first reported 2026-12-20T04:52:08Z, 13.2 days before this story).

Strategic usage carried over from I-0506: analyzer 1m3s, 0.8742 USD.

### Planning

**Cause, read in the code.** The issue has two halves, and both still hold.

- **The approval.** `approve` in `flai/internal/upgrade/approve.go` records a file's hash, approver, and time, and no decision for its blocks. Two things follow: `flai upgrade status` still counts the blocks open when every file is approved, and `finishSettled` in `finish.go` leaves the file out of the merge commit's "Settled by hand", since it compares content alone.
- **The names.** ADR-0398 says `--erase` and `erased`; the code says `--approve` and `approved`.

**Solution.** An approval settles each block of the file that is still open, and names it. The merge commit then lists each file with a settled block.

The code's names stay, recorded in a new ADR. S-1021 chose them because the action also approves a merge, and its criterion asked for them. ADR-0400 §2, accepted later, lists `approved` among a block's decisions. A rename would change the command, the host API, the dashboard, and sessions already on disk, and a dashboard and a flai of different ages would disagree on the word.

**Left out.** ADR-0398 §6 also names `--reopen`, which the code does not have: a decision is changed by taking another action on the block. I-0506 does not report it, so this story does not add it. The plan's thread says so.

**Touches.** The story declared none.

- Issue: `approve.go` and the issue's own file.
- Design: `template.md`, `strategic-agents.md`, `flai-cli.md`, and `flaiover-dashboard.md` describe the approval, its answer, or the flag's name. `design/adrs/README.md` is the index the new ADR is added to. The ADR's own file has no number yet.
- Layout: `finish.go`, `flai/cmd/upgrade_session.go`, and `flai/internal/hostapi/upgrade.go` print or read the result, and each has its test file. `blocks_test.go` has tests that approve a file and expect a block still open. `flaiover/src/lib/upgrade.ts` types the answer, and the page's test shows it.
- Guides: `docs/users/flai.md` and `docs/users/flaiover.md` say what an approval does, and `docs/users/flai-reference.md` is generated from the command's help.
- Generated: `design/issues/summary.md`, which closing the issue rewrites.
- Co-change also lists `session.go`, `resolve.go`, `blocks.go`, `flai/cmd/upgrade.go`, `flai/cmd/upgrade_block.go`, `flai/cmd/upgrade_resolve.go` with its test, `docs/operators/settings.md`, and `flaiover/src/lib/server/agent.ts`. They are left out: the decisions and their labels are there already, no flag changes, and the answer's new field is optional to the dashboard.

**Tags and topics.** `flai` and `flaiover` are the components the story delivers to. The topics are ADR-0398's.

**Forecast.** flai's 58m stands. S-1095, a fix in the same package with an equal number of tasks, took 51 minutes of agent time. The delivery is flai's, from the pull order as it was on 2027-01-02.

**Cost of delay.** flai's 12.50 USD a week stands: 5 minutes lost per weekly cycle at 150 USD an hour. It is an upper figure, since the second of the two occurrences is the analysis reading the code, not time lost in use.
