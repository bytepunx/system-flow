---
id: I-0435
title: flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed
class: efficiency
status: closed
count: 1
cost: 10m
first_reported: 2026-12-02T06:05:15Z
last_reported: 2026-12-02T06:05:15Z
updated: 2026-12-02T20:14:19Z
---

# I-0435 flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed

## Description
flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed

## Instances

### 2026-12-02T06:05:15Z
Story: S-0864.
On TH-1349 (S-0864), the orchestrator recommended that the operator set `analysis.agent` back to harness `claude-code`, saying it changes no files itself. On 2026-12-02, after 48h with no answer, flai serve confirmed the recommendation under `orchestration.permissions.confirm_after`, unblocked S-0864, and started its agent again. Nobody had made the change, so `system-flow.yaml` still named `meclod`. The analyzer step was refused again with the same error, and the story had to ask again. A recommendation whose action is the operator's, not the agent's, should not be auto-confirmed. Failing that, the agent should not be started again until the action it names has been taken.

## Remediation
Closed 2026-12-02T20:14:19Z: Duplicate of I-0441, which the analyzer filed under the same title from design/analysis/2026-12-02-all.md, with this occurrence as its evidence. Choose that one at acceptance.
