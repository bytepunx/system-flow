---
id: I-0579
title: flai plan, analyze, curate, role run, and serve orchestrator start drop the actions of a start flai serve refuses by rule
class: defect
status: open
count: 1
cost: 5m
first_reported: 2026-12-29T19:45:01Z
last_reported: 2026-12-29T19:45:01Z
updated: 2027-01-02T08:59:42Z
---

# I-0579 flai plan, analyze, curate, role run, and serve orchestrator start drop the actions of a start flai serve refuses by rule

## Description
flai plan, analyze, curate, role run, and serve orchestrator start drop the actions of a start flai serve refuses by rule

## Instances

### 2026-12-29T19:45:01Z
Story: S-1071.
Found by reading the code while S-1071 made these starts' failures keep their steps. strategicRefused (flai/internal/serve/role.go) wraps a *Refused with the actions that resolve it. The commands make a new error from its words alone, fmt.Errorf("rule: %s", no.Why), in flai/cmd/plan.go, analyze.go, curate.go, role.go (twice), assistant.go, and serve_agent_run.go (the orchestrator's). So the fatal event names no actions, and neither does the host API's error, but for the Turn on that the host API adds itself for a host action that is off. agentNow, for a story's agent, re-wraps the error with errorActions and keeps them. A start that failed, which is no rule's refusal, is not affected. Not reproduced by a run.

## Remediation

Story S-1181 remediates this issue, created from it at 2027-01-02T08:59:42Z.
