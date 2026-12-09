---
id: I-0440
title: The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts
class: defect
status: closed
count: 1
first_reported: 2026-12-02T20:10:12Z
last_reported: 2026-12-02T20:10:12Z
updated: 2026-12-09T01:53:22Z
usage:
  strategic:
    - kind: analyzer
      seconds: 106
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 8
          output: 7072
          cache_read: 799263
          cache_write: 38597
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 35
          output: 14895
          cache_read: 2105039
          cache_write: 49847
          cost: 0.1326
---

# I-0440 The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts

## Description
The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts

## Instances

### 2026-12-02T20:10:12Z
Report: design/analysis/2026-12-02-all.md.
Found by the analysis of 2026-12-02 (Finding 1). S-0864's branch records the same finding as I-0436 under this title, which main does not hold yet, so the two fold at its acceptance (ADR-0126). The dashboard's Agents page saved analysis.agent.harness meclod, a program and not a harness; manifest set, flai agent set, and flai check accept any name of the pattern, and only the start refuses. The weekly analysis-cadence instance S-0864 stopped at its analyzer step for 62 hours, from the first refusal to the operator's fix.

## Impact
flai stats aging[]: S-0864 in progress 223,226 s (2d14h), over_p85. Serve journal: analyze failed at 2026-11-30T06:01:53Z and 2026-12-02T06:04:59Z with "flai cannot start harness \"meclod\"; it can start claude-code, command, container, opencode"; the operator's commit dc277233b set it back and the analyzer started at 2026-12-02T20:01:02Z. Commit b5376ac41 (2026-11-29, from the dashboard's settings) wrote harness meclod. flai/internal/manifest/agent.go validate() checks the name's pattern only; membership is checked at start, flai/internal/harness/harness.go UnknownRefusal; flai check passes it. ADR-0101 Consequences: "the dashboard cannot offer a value flai would refuse".

- time_lost_per_cycle: 62h

## Remediation

Found by the analysis in [2026-12-02-all.md](../analysis/2026-12-02-all.md).

Story S-0918 remediates this issue, created from it at 2026-12-09T00:06:29Z.
Closed 2026-12-09T01:53:22Z: S-0918: validate in flai/internal/manifest/agent.go now refuses any harness but those flai can start (claude-code, command, container, opencode, the keys of harness.Adapters, which a test in flai/internal/harness keeps in step) and none, naming them, so every save (the dashboard's settings.manifest and settings.default_agent, flai manifest set, flai agent set, flai edit, flai story new) refuses analysis.agent harness meclod and flai check reports one already written; TestAgentValidateRefusesAHarnessFlaiCannotStart and the tests of each entry point reproduce it
