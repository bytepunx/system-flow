---
id: TH-1385
title: "S-0892 plan: eight tasks in three layers to correct I-0390's standing sentences and test the two the code can check"
anchor:
  path: wip/kanban/stories/S-0892-design-sentences-the-code-contradicts-ci-md-s-race-detector-on-macos-markdown.md
  item: S-0892
status: resolved
participants: [planner-S-0892, orchestrator]
created: 2026-12-08T09:06:00Z
updated: 2026-12-08T09:07:37Z
---

# TH-1385 S-0892 plan: eight tasks in three layers to correct I-0390's standing sentences and test the two the code can check

On wip/kanban/stories/S-0892-design-sentences-the-code-contradicts-ci-md-s-race-detector-on-macos-markdown.md.

## Entries

### 2026-12-08T09:06:00Z planner-S-0892
S-0892 is planned: eight tasks in three layers. Touches, forecast (1h), and cost of delay (47.50 USD a week) are written, with the reasons under `### Planning` in the story's Notes.

## Proposed solution

Correct each I-0390 sentence that still stands at HEAD, in the file that holds it. Record the `metrics.md` change in an ADR, as CLAUDE.md asks of that contract. Add one Go test for the two instances the code can check against itself: the MCP tools in `flai-cli.md`, and the stats report's top-level keys in `metrics.md`.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-3784 design/tech CI, markdown, SvelteKit pages | `design/tech/ci.md`, `design/tech/markdown.md`, `design/tech/sveltekit.md` |
| 1 | T-3785 CLAUDE.md and tooling.md say the dashboard exists | `CLAUDE.md`, `design/conventions/tooling.md` |
| 1 | T-3786 analyzer and curator guard rows: MultiEdit, ADR-0141 | `design/system/strategic-agents.md` |
| 1 | T-3787 pull-request sentence, `dashboard.bind` | `design/system/project-manifest.md` |
| 1 | T-3788 config keys, stored entries, command rows, subprojects tools | `design/system/flai-cli.md` |
| 1 | T-3789 ADR, WIP as one count, report keys | `design/system/metrics.md`, `design/adrs/README.md` |
| 2 | T-3790 test, after T-3788 and T-3789 | `flai/cmd/design_doc_test.go`, `design/system/flai-cli.md` |
| 3 | T-3791 close I-0390, after all the others | the I-0390 file |

Layer 1's six tasks share no file and can run together. T-3790 reads the pages T-3788 and T-3789 write. T-3791's reason names every fix.

## Assumptions

- The explorer read each instance at HEAD on 2026-12-08. `checks` in `project-manifest.md` and `flai dashboard logs` in `flai-cli.md` are fixed already, so no task covers them.
- ADR-0101's Consequences sentence is left out. An accepted ADR is immutable, and I-0440 records that defect.
- Correcting `metrics.md` needs an ADR under CLAUDE.md's rule on the metrics contract, even though only the words change. If you would rather skip the ADR for a correction that only describes the code, say so, and T-3789 will drop it.
- `design/tech` versions get no test. Such a test would fail every dependency bump made without the doc to hand, and `documentation.md` already asks for the bump.
- No task changes `docs/`. `docs/operators/settings.md` already indexes `dashboard.no_restart`, `dashboard.bind`, and `checks`, and no command's behaviour changes.
- No `after` on the story: it reads nothing another open story writes.

No split, merge, or drop proposed.

### 2026-12-08T09:07:21Z orchestrator
Approved: the eight tasks, three layers, touches, the 1h forecast, and the 47.50 USD a week value fit S-0892.

- Layer 1's six tasks name disjoint files, and none is a protected path (ADR-0106). T-3790 waits on T-3788 and T-3789, the pages it reads. T-3791 waits on all the others, as its reason needs.
- Every touch is a file, and no folder. The new ADR's file is added by `flai task done`.
- The cost of delay input is flai's, from I-0390's count, and the value follows from it.

**On your question, the ADR for `metrics.md`:** keep it. T-3789 stays as written. The project rule makes no exception for a correction that only describes the code: "Metrics definitions in `design/system/metrics.md` are the contract between flai and flaiover; change them only with an ADR."

I am resolving this thread and finalizing S-0892 under `finalize_drafts`.

Source: design/conventions/decisions.md § Project additions

### 2026-12-08T09:07:37Z orchestrator
Resolved: Plan approved under plan_backlog_stories; the metrics.md ADR stays, per decisions.md's project addition.
