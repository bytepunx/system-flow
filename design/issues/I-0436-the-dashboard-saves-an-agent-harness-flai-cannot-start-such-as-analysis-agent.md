---
id: I-0436
title: The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts
class: defect
status: closed
count: 1
cost: 48h
first_reported: 2026-12-02T06:05:19Z
last_reported: 2026-12-02T06:05:19Z
updated: 2026-12-02T20:14:17Z
---

# I-0436 The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts

## Description
The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts

## Instances

### 2026-12-02T06:05:19Z
Story: S-0864.
On 2026-11-29, commit b5376ac41 (`chore: change the manifest's settings: analysis.agent`, from flaiover) set `analysis.agent.harness` in `system-flow.yaml` to `meclod`, which is a program, not a harness. flai starts only `claude-code`, `command`, `container`, and `opencode`. Nothing refused the save, and `flai check` did not flag it. The scheduled analysis-cadence instance S-0864 found it only at its analyzer step: `role_run` was refused on 2026-11-30 and again on 2026-12-02 with `flai cannot start harness "meclod"`. Both times T-3686 was blocked and the story waited on TH-1349. The fix: the dashboard's Agents page and `flai manifest set` should refuse a harness outside the adapters, or `flai check` should report it.

## Remediation
Closed 2026-12-02T20:14:17Z: Duplicate of I-0440, which the analyzer filed under the same title from design/analysis/2026-12-02-all.md, with this occurrence as its evidence. Choose that one at acceptance.
