---
id: S-1173
type: story
nature: improvement
title: The ADR index and the issues summary are written again only in a shell, with flai check --fix, flai adr index, or flai issue summary
status: backlog
owner: alex
created: 2027-01-02T08:59:34Z
updated: 2027-01-02T12:36:52Z
transitions: []
tags: [cli, dashboard]
topics: [dashboard]
touches: [flai/internal/adrindex/commit.go, flai/internal/adrindex/commit_test.go, flai/internal/adr/adr.go, flai/internal/docedit/docedit.go, flai/internal/docedit/adr_index_test.go, flai/cmd/doc.go, flai/internal/check/fix.go, flai/internal/check/fix_test.go, flai/internal/check/check_docs.go, flai/internal/check/check_records.go, flai/internal/hostapi/main_generate.go, flai/internal/hostapi/main_generate_test.go, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/checkout.ts, flaiover/src/lib/components/MainCheckout.svelte, flaiover/src/lib/components/MainCheckout.svelte.test.ts, design/components/flaiover/src/lib/components/MainCheckout.examples.json, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flai-reference.md, docs/users/flaiover.md, docs/operators/index.md, design/issues/I-0533-the-adr-index-and-the-issues-summary-are-written-again-only-in-a-shell-with.md, design/issues/summary.md]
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
      seconds: 411
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 26629
          cache_read: 4248497
          cache_write: 319590
          cost: 3.9391
    - kind: orchestrator
      seconds: 70
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 13
          output: 89
          cache_read: 525826
          cache_write: 129730
          cost: 0.8229
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:34Z
  value: 10
  by: planner-S-1173
  at: 2027-01-02T12:34:52Z
forecast:
  duration: 1h11m
  delivery: 2027-01-04T17:13:00Z
  basis: "Its own forecast of 1h11m; 47th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1168, S-1169, S-1170, S-1171 and S-1172."
  by: flai
  at: 2027-01-02T12:36:52Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:36:22Z
---
# S-1173 The ADR index and the issues summary are written again only in a shell, with flai check --fix, flai adr index, or flai issue summary

## Goal

This story remediates [I-0533](../../../design/issues/I-0533-the-adr-index-and-the-issues-summary-are-written-again-only-in-a-shell-with.md), "The ADR index and the issues summary are written again only in a shell, with flai check --fix, flai adr index, or flai issue summary". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0533 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0533 is closed with `flai issue close I-0533 --reason` saying what fixed it

## Tasks
- T-5067 Saving a proposed ADR writes the ADR index in the same save and commit
- T-5068 main.status names each generated file that is out of date, and main.generate writes it again
- T-5069 Ops › Main checkout names the generated files that are out of date and draws Write them again
- T-5070 The operators guide no longer lists writing the ADR index or the issues summary again as a shell step, and I-0533 is closed

## Notes

Cost of delay inputs set by flai from I-0533. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:23:37Z, 8.7 days before this story).

### Planning

Planned on 2027-01-02 by planner-S-1173, from a reading of the code of flai 1.144.7. No test was run.

- **When the step is needed.** flai generates the ADR index from the ADR files and the issues summary from the issue files. Every flai command that changes an ADR or an issue writes them again, and so does every acceptance ([ADR-0363](../../../design/adrs/0363-every-acceptance-writes-the-generated-files-again-in-the-main-checkout-from-the.md)). Two cases are left.
  - The operator edits the title or the status of a proposed ADR in the dashboard. The save leaves the index behind, so flai refuses the save, and tells the operator to run `flai check --fix`. That command cannot help, since nothing was saved.
  - Someone edits one of the files by hand on the main checkout. The generated file is then out of date until the next acceptance.
- **The solution.** A save of an ADR writes the index too, in the same commit. For the rest, the page Ops › Main checkout names each generated file that is out of date and draws the button **Write them again**, which runs a new host API write, `main.generate` ([ADR-0402](../../../design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md)).
- **No new ADR.** `main.generate` is one more method of the kind [ADR-0429](../../../design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md) decides: it changes only the main checkout, so it takes no host action, and it loses nothing. A save that writes a generated file beside its source follows [ADR-0150](../../../design/adrs/0150-a-token-save-from-the-design-page-lands-on-main-and-flai-writes-the-stylesheet.md), which does so for the design tokens.
- **Not chosen.** Having `flai serve` watch the files and write them on its own. It would write into the main checkout while agents and people write there, for a case the next acceptance settles.
- **Left as it is.** The findings of `flai check` keep their commands, since they answer someone who typed `flai check`. An issue file or an accepted ADR that a hand edit broke is corrected where it was edited: the page names the file and the reason.
- **Layers.** T-5067, then T-5068, then T-5069, then T-5070. Each waits for the one before, since it writes a document that one writes too, and T-5069 also draws what T-5068 serves.
- **`after`.** None: the story reads no other open story's output. S-1150 and S-1170 change the same page and its method, and a trial merge judges both.
- **Touches.** The story declared none. All are files.
  - Goal and criteria: `check_docs.go`, `check_records.go`, and `fix.go` with its test, which the issue names, the issue, and its summary.
  - Layout: `docedit.go` holds the save, and `adr.go` the code that commits an index, which moves to `commit.go` in `adrindex`. `main_status.go`, `action.go`, `checkout.ts`, and `MainCheckout.svelte` hold what is extended, with their tests and the component's examples. `main_generate.go`, `commit.go`, and the tests of both are new, as is `adr_index_test.go`.
  - Convention: `contract_test.go`, `guardreads_test.go`, and `agent.ts`, which list each host API method.
  - Design: `flai-cli.md` and `flaiover-dashboard.md` describe the save, the methods, the page, and the gap. The three guides do the same for users and operators, and `doc.go` holds the help that `flai-reference.md` is generated from.
  - Left out of what co-change lists: `settings.md`, since no setting is added; `workflow.md`, `strategic-agents.md`, and `project-manifest.md`, which do not describe this; the template's changelog, since no template file changes; and `writes_test.go`, since a new method's calls are covered in its own test file.
- **Forecast 1h11m**, as `flai forecast` gives it from 2 criteria and 31 touches. Unadjusted: 29 done stories of 18 to 32 touches that changed the host API and a dashboard component together have a median of 1h9m of agent time.
- **Cost of delay 10 USD a week**, as `flai cod` gives it: 4 minutes lost each weekly cycle at 150 USD an hour. Unadjusted, since the issue has one occurrence, which was found in an inventory. That the editor refuses such a save was found in planning, and nobody is recorded to have met it.
