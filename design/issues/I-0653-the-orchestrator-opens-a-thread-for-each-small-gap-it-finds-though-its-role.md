---
id: I-0653
title: The orchestrator opens a thread for each small gap it finds, though its role file lets it record an issue
class: efficiency
status: open
count: 2
first_reported: 2027-01-02T09:05:32Z
last_reported: 2027-01-02T09:05:42Z
updated: 2027-01-02T09:06:01Z
---

# I-0653 The orchestrator opens a thread for each small gap it finds, though its role file lets it record an issue

## Description
The orchestrator opens a thread for each small gap it finds, though its role file lets it record an issue

## Instances

### 2027-01-02T09:05:32Z
Shown by TH-1731, which says that recording issues is outside the orchestrator's permissions. Its role file, `design/workflows/roles/orchestrator.md`, lists `flai issue new` and `flai issue bump` among its commands, with no permission to turn on. The rules for the orchestrator in `design/conventions/strategic-agents.md` never mention issues, so it asks the operator for each gap a verifier reports. What would stop the question: a rule there, and in the template's copy, that the orchestrator records a gap that holds no story as an issue itself, counts one that is recorded already, and opens no thread for it.

### 2027-01-02T09:05:42Z
Shown again by TH-1762, TH-1763, TH-1794, TH-1801, TH-1809, TH-1822, TH-1847, and TH-1851: each asks for one issue, with no story, for a gap a verifier found, and none of them holds a story. They waited one to three days.

## Remediation

Story S-1238 remediates this issue, created from it at 2027-01-02T09:06:01Z.
