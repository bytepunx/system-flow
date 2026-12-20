---
id: S-1016
type: story
nature: feature
title: flai upgrade diff shows each line of a template upgrade with its provenance against the previous template version
status: done
parent: E-0042
owner: alex
created: 2026-12-19T19:38:12Z
updated: 2026-12-19T23:08:32Z
transitions:
  - to: ready
    at: 2026-12-19T19:53:14Z
    by: alex
  - to: in-progress
    at: 2026-12-19T20:54:59Z
    by: agent-S-1016
  - to: review
    at: 2026-12-19T23:05:39Z
    by: agent-S-1016
  - to: validating
    at: 2026-12-19T23:07:52Z
    by: flai
  - to: done
    at: 2026-12-19T23:08:32Z
    by: orchestrator
tags: [cli, template]
topics: [template, cli, go]
touches: [flai/internal/upgrade/base.go, flai/internal/upgrade/base_test.go, flai/internal/upgrade/provenance.go, flai/internal/upgrade/provenance_test.go, flai/cmd/upgrade.go, flai/cmd/upgrade_diff.go, flai/cmd/upgrade_diff_test.go, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/system/template.md, design/system/flai-cli.md, design/issues/I-0504-testroundtriprepositoryitems-validates-items-against-the-baseline-workflow-so.md, design/issues/summary.md, flai/internal/workitem/workitem_test.go]
after: [S-1015]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 7853
  priced_by: harness
  turns:
    - day: 2026-12-19
      ceremony: 1
      work: 55
  subagents:
    - type: general-purpose
      runs: 3
      calls: 79
      cost: 4.9413
      last: 2026-12-19T21:44:47Z
  models:
    - model: claude-opus-5-5
      input: 288
      output: 224866
      cache_read: 24017664
      cache_write: 1033334
      cost: 15.5207
  strategic:
    - kind: orchestrator
      seconds: 63
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 16
          output: 102
          cache_read: 543050
          cache_write: 86065
          cost: 0.2318
        - model: claude-sonnet-5-5
          input: 4
          output: 835
          cache_read: 50627
          cache_write: 12847
          cost: 0.0543
cost_of_delay:
  value: 45.45
  by: planner-E-0042
  at: 2026-12-19T19:47:27Z
forecast:
  duration: 50m
  delivery: 2026-12-20T02:57:00Z
  basis: "Its own forecast of 50m; 7th in the pull order with an in-progress limit of 2, behind S-1014, S-1017, S-1020, S-1019, S-1021, S-1022 and S-1018."
  by: flai
  at: 2026-12-19T20:54:54Z
finalized:
  by: alex
  at: 2026-12-19T19:52:54Z
---
# S-1016 flai upgrade diff shows each line of a template upgrade with its provenance against the previous template version

## Goal

An operator or an agent can see, for any file a template upgrade changes, where each line came from, so that a merge is judged line by line. flai renders the previous template version as the merge base, merges the project's file over the new render three ways, and gives each line of the result its class as S-1015's ADR fixes them.

## Acceptance criteria

- [x] flai renders the template at the ref, version, and variables `system-flow.lock.yaml` records, in memory, as the merge base, and says why when it cannot: no lock, a local template directory, or a ref gone from the remote
- [x] For a file, flai merges the project's file over the new render against the base, and gives each line of the result its class: unchanged template line, project line, project line dropped, template line dropped, or conflict; the conflicting lines are grouped into blocks, each with its base, template, and project text
- [x] The same classification takes any result text, such as a file a merge agent wrote, so a later session classifies the file on disk
- [x] `flai upgrade diff <path>` prints the result with each line's class, and `--json` gives the lines, their classes, and the blocks; `flai upgrade diff` with no path lists each file the upgrade would change with its count per class
- [x] With no base, as ADR-0398 §2 says after the operator's answer on choice 6: content both sides hold is matched however it moved or was wrapped, a run only one side holds is kept, as `template` or `project` lines, and only a run where the two sides hold different lines at the same place is a conflict, one block per run
- [x] Unit tests cover a file the project never changed, one the project added lines to, one both sides changed in different places, one both changed in the same place, a marker file, the kept workflow file, and a file with no base
- [x] `docs/users/flai.md` gains a subsection, `Each line's provenance`, under `Upgrade to a newer template`; the reference is regenerated; and `design/system/template.md` gains a subsection, `Provenance`, under `An assisted upgrade`

## Tasks
- T-4313 Render the previous template version from the lock as the merge base
- T-4314 Merge a project's file over the new render three ways and give each line its class
- T-4316 flai upgrade diff prints a file's lines with their classes, or each changed file's counts
- T-4317 The user guide, the template design, and the CLI design describe each line's provenance
- T-4344 The repository round-trip test judges items against the repository's workflow, not the baseline

## Notes

- Today `upgrade.Compute` (`flai/internal/upgrade/upgrade.go`) renders the new template in memory through `template.Render` with `Options.Collect`, and the lock (`flai/internal/lock/lock.go`) holds only a hash per path, the template's repo, ref, and version, and the variables. The base is rendered again from those, as `resolveTemplate` in `flai/cmd/new.go` resolves a template.
- This story changes nothing on disk: it reads and prints. The session that writes the merge is a story of its own.
- Criterion 5 was planned before the operator answered choice 6 on TH-1553 (D-0776), when it read "each line that differs from the new render is a conflict, as the ADR says". The accepted ADR-0398 §2 says otherwise, so S-1016's agent reworded it to the ADR it defers to; the same content matching applies with a base too.

### Planning

- Touches, all files:
  - `flai/internal/upgrade/base.go`, `provenance.go`, and their tests: layout. New files beside `upgrade.go`, one per concern, so T-4313 and T-4314 run together.
  - `flai/cmd/upgrade_diff.go`, its test, and `flai/cmd/upgrade.go`: layout. The subcommand sits beside the command that registers it.
  - `docs/users/flai-reference.md` and `docs/operators/settings.md` (26% co-change): both generated by `make flai-reference` from the commands and their flags.
  - `docs/users/flai.md` and `design/system/template.md`: design (criterion 7). `design/system/flai-cli.md`: co-change (55%); it names each command.
  - Left out: `docs/operators/index.md` (21%), `design/system/workflow.md` (14%), `template/CHANGELOG.md` (14%; no template file changes), and the dashboard documents. `flai/internal/template/source.go` and `flai/cmd/new.go` are read for `Resolve` and `resolveTemplate`, not changed; T-4313 widens to them if resolving an old ref needs a change there.
- `after`: S-1015, whose ADR fixes the merge base, its fallback when none can be rendered, and the line classes this story implements.
- Tasks: layer 1 holds T-4313 (the base) and T-4314 (the classes), apart in files and run together; layer 2 T-4316 (`flai upgrade diff`), which reads both; layer 3 T-4317 (the documents), which describes the command as built.
- Documents: this story writes its own subsections, `Each line's provenance` in `docs/users/flai.md` and `Provenance` in `design/system/template.md`, apart from S-1015's section and S-1017's subsections.
- Forecast 50m, over the 38m `flai forecast` gives for size 19 (118 s per unit over 187 done stories in the large band). A three-way line merge with five classes and blocks, and a base rendered from an old ref with three fallbacks, is more algorithm per touch than a typical story of that size. The delivery is the 16:06 `flai forecast` plays out, moved by the 12m added.
- Cost of delay 45.45 USD a week: `flai cod`'s share of E-0042's 500 USD a week by its 50m of 9h10m. Kept as given.
- 2026-12-19T23:07:52Z: moved to validating: approved by orchestrator at 2026-12-19T23:07:17Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: d8f9e497e108069e1e5300d055182757ab9e1a09
- Lane: S-1016-20261219T230753Z
- Enqueued verified: d8f9e497e108069e1e5300d055182757ab9e1a09
- At: 2026-12-19T23:08:32Z

Verdict: pass, all 7 criteria met and the close-out passed at the branch head d8f9e49.
- 1: flai/internal/upgrade/base.go, flai/internal/upgrade/base_test.go
- 2: flai/internal/upgrade/provenance.go, flai/internal/upgrade/provenance_test.go
- 3: flai/internal/upgrade/provenance.go, flai/internal/upgrade/provenance_test.go
- 4: flai/cmd/upgrade.go, flai/cmd/upgrade_diff.go, flai/cmd/upgrade_diff_test.go
- 5: flai/internal/upgrade/provenance.go, flai/internal/upgrade/provenance_test.go, flai/cmd/upgrade_diff_test.go
- 6: flai/internal/upgrade/provenance_test.go, flai/internal/upgrade/base_test.go, flai/cmd/upgrade_diff_test.go
- 7: docs/users/flai.md, docs/users/flai-reference.md, design/system/template.md, design/system/flai-cli.md, docs/operators/settings.md
