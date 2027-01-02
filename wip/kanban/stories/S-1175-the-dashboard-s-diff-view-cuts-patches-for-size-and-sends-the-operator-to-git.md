---
id: S-1175
type: story
nature: improvement
title: The dashboard's diff view cuts patches for size and sends the operator to git diff in a shell for the rest
status: backlog
owner: alex
created: 2027-01-02T08:59:36Z
updated: 2027-01-02T12:58:16Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard, git]
touches: [flai/internal/storygit/diff.go, flai/internal/storygit/diff_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/internal/guard/guard_tables.go, flai/cmd/stream_diff_test.go, "flaiover/src/routes/api/items/[id]/diff/patch/+server.ts", "flaiover/src/routes/api/items/[id]/diff/patch/patch.test.ts", flaiover/src/lib/server/agent.ts, flaiover/src/lib/components/DiffView.svelte, flaiover/src/lib/components/DiffView.svelte.test.ts, design/components/flaiover/src/lib/components/DiffView.examples.json, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, design/issues/I-0535-the-dashboard-s-diff-view-cuts-patches-for-size-and-sends-the-operator-to-git.md, design/issues/summary.md]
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
      seconds: 203
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 23858
          cache_read: 3231115
          cache_write: 267826
          cost: 3.2661
    - kind: orchestrator
      seconds: 97
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 18
          output: 132
          cache_read: 919195
          cache_write: 110901
          cost: 1.2931
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:36Z
  value: 10
  by: planner-S-1175
  at: 2027-01-02T12:42:07Z
forecast:
  duration: 1h
  delivery: 2027-01-04T16:50:00Z
  basis: "Its own forecast of 1h; 48th in the pull order with an in-progress limit of 2, behind S-0998, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1168, S-1169, S-1170, S-1171, S-1172, S-1173 and S-1174."
  by: flai
  at: 2027-01-02T12:58:16Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:43:37Z
---
# S-1175 The dashboard's diff view cuts patches for size and sends the operator to git diff in a shell for the rest

## Goal

This story remediates [I-0535](../../../design/issues/I-0535-the-dashboard-s-diff-view-cuts-patches-for-size-and-sends-the-operator-to-git.md), "The dashboard's diff view cuts patches for size and sends the operator to git diff in a shell for the rest". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0535 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0535 is closed with `flai issue close I-0535 --reason` saying what fixed it

## Tasks
- T-5074 flai answers one changed file's patch from any place in it, with a new read, stream.patch
- T-5075 The review page shows the rest of a cut patch, a part at a time, from a button in the file's panel
- T-5076 The operators guide no longer lists git diff as a shell step, and I-0535 is closed

## Notes

Cost of delay inputs set by flai from I-0535. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:23:38Z, 8.7 days before this story).

### Planning

Planned on 2027-01-02 by planner-S-1175, from a reading of the code.

- **What goes wrong.** flai sends at most 64 KiB of a file's patch to the review page, and nothing of the files that come after the first 768 KiB. No method returns what was cut, so the page tells the operator to run `git diff`.
- **The solution.** A new read of the host API, `stream.patch`, answers one file's patch from a given place, in parts of at most 256 KiB. A cut file's panel gets a button that adds the next part, until the whole patch is shown.
- **Why not higher limits.** A limit is still met by a larger file, and every review would load what few need. One message between flai and the dashboard holds at most 16 MiB, so the whole of a large patch cannot be promised in one answer.
- **Why a method of its own.** An older flai would pass over a new parameter of `stream.diff` and answer the whole cut diff again. A missing method is something the dashboard already knows how to say, with **Upgrade flai**.
- **No new ADR, and no host action.** The method reads what `stream.diff` reads already, for the same reader. [ADR-0385](../../../design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md) asks for the shell step to go.
- **Left out.** The command `flai stream diff` prints no hunks and gains no flag.
- **Layers.** T-5074, then T-5075, which calls its method, then T-5076.
- **`after`.** None: the story reads no other open story's output. S-1120 plans to move what the host API promises into a package of its own. If it lands first, the list of methods may be in another file than T-5074 names.
- **Touches.** The story declared none. All are files.
  - Goal and criteria: `DiffView.svelte`, which shows the sentence, with its test and examples; the issue and its summary.
  - Layout: `diff.go` cuts the patches, and its test is new. `reads.go` with its test, `guard_tables.go`, and `agent.ts` each list the host API's methods. `stream_diff_test.go` tests the diff today. The route and its test are new.
  - Design: `flai-cli.md` and `flaiover-dashboard.md` describe the method, the route, the page, and the gap, and the three guides do the same for users and operators.
  - Left out of what co-change lists: `flai-reference.md` and `settings.md`, since no command or setting is added; `workflow.md`, `strategic-agents.md`, and `project-manifest.md`, which do not describe this; and the template's changelog, since no template file changes.
- **Forecast 1h**, against the 45m `flai forecast` gives. Fourteen done stories of 14 to 34 touches that changed the host API and a dashboard component together took 40m to 4h3m of agent time, with a median of 71m. This one is smaller than most of them, with one read and one button. The delivery is moved by the same 15 minutes.
- **Cost of delay 10 USD a week**, as `flai cod` gives it: 4 minutes lost each weekly cycle at 150 USD an hour. Unadjusted, since the issue has one occurrence, found in an inventory and not met in use.
