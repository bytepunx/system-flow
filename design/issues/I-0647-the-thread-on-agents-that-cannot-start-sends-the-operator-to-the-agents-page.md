---
id: I-0647
title: The thread on agents that cannot start sends the operator to the Agents page for a sub-agent option that page does not show
class: defect
status: open
count: 1
first_reported: 2027-01-02T09:05:14Z
last_reported: 2027-01-02T09:05:14Z
updated: 2027-01-02T09:05:14Z
---

# I-0647 The thread on agents that cannot start sends the operator to the Agents page for a sub-agent option that page does not show

## Description
The thread on agents that cannot start sends the operator to the Agents page for a sub-agent option that page does not show

## Instances

### 2027-01-02T09:05:14Z
Shown by TH-1794, from reading the code and not tried on the page. The text in `flai/internal/serve/refused_thread.go`, and the same advice in `docs/operators/index.md`, say to fix a strategic agent's refused option on the Agents page in its own settings. That page shows no sub-agent role of those blocks, such as `planning.agent.roles.verify.config`. flai refuses to save such an option since S-1091, so it comes only from a hand edit, another host, or an older flai. Until it is fixed, `flai check` names the right step. The fix: show those roles on the Agents page, which fits ADR-0385, or have the thread give the step of `blockRemoval` in `flai/internal/check/hostchecks.go`.

## Remediation
