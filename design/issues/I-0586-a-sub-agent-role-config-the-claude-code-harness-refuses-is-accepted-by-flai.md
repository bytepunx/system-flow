---
id: I-0586
title: A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed
class: defect
status: closed
count: 1
cost: 48h
first_reported: 2026-12-30T05:54:00Z
last_reported: 2026-12-30T05:54:00Z
updated: 2026-12-30T15:13:19Z
---

# I-0586 A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed

## Description
A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed

## Instances

### 2026-12-30T05:54:00Z
Story: S-1068.
Report: design/analysis/2026-12-30-all.md.
Found by the analysis of 2026-12-30 (Finding 1), run as S-1068's analyzer step. The operator set the default agent from the dashboard with a config for the explore role. flai took and committed it, and the claude-code adapter refused every start that carried it for four days: the orchestrator once, then never tried again until the default was fixed; the planner 665 times; the curator 11 times. Nothing reached a thread, so the operator, away from 2026-12-25T22:46Z to 2026-12-28T18:53Z, learned of it only on return. S-1068, made on schedule on 2026-12-28T06:00Z, copied the refused block and failed again 16 minutes after the default was fixed and again on 2026-12-30T05:44:01Z. Three parts to remedy: check a role's config against the harness where it is set (flai agent set, the dashboard's form, flai check); raise a strategic start refused by rule on a thread to the operator, once, as a failed login is (ADR-0332); and list or repair the open stories whose own agent block carries a setting the harness refuses.

## Impact
Journal ~/.flai/serve/journal.jsonl, project sf: settings.default_agent at 2026-12-24T18:14:21Z took --role-config=explore.effort=medium (outcome done, autocommitted). flai/internal/harness/adapters.go line 449 refuses it at each start: "claude-code takes no config for role %s; it takes a model". 678 failed starts with those words from 2026-12-24T18:38:58Z to the fix at 2026-12-28T18:59:42Z (planner 665 for S-1061 to S-1067, curator 11, orchestrator 1, S-1068's agent 1), and 2 more of S-1068 after it. No serve.orchestrate entry between 2026-12-24T18:38:58Z and 2026-12-28T19:00:12Z (96h21m). No thread under wip/ carries the refusal's words. flai stats: waiting.longest[] S-1046 242,972 s, S-1045 241,476 s, S-1057 239,811 s in review while accept_reviews was on; S-1068 queue_time_seconds 171,942, started only after the assistant edited its agent block at 2026-12-30T05:45:47Z.

- time_lost_per_cycle: 48h

## Remediation

Found by the analysis in [2026-12-30-all.md](../analysis/2026-12-30-all.md).

Story S-1091 remediates this issue, created from it at 2026-12-30T12:32:54Z.
Closed 2026-12-30T15:13:19Z: Fixed in S-1091 under ADR-0417. The harness's adapter says which options and sub-agent roles it refuses, and every write of an agent block (flai agent set, flai edit, flai story new, flai manifest set, the host API, and the MCP server) refuses them in the harness's own words (T-4699, T-4701). A start that a refused option still stops opens one thread to the operator, which flai serve keeps current and resolves (T-4703). A story that keeps a refused block copied from the default is listed by flai check as agent.refused and on that thread, and the story's editor shows the option and removes it (T-4700, T-4702).
