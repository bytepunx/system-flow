---
id: I-0628
title: The Claude Code check and the formula check leave out the assistant and the merger, so a project with only their host actions on gets no permission-prompt check, and flai check passes a role step flai refuses to start
class: defect
status: open
count: 1
first_reported: 2027-01-01T04:09:21Z
last_reported: 2027-01-01T04:09:21Z
updated: 2027-01-02T09:00:51Z
---

# I-0628 The Claude Code check and the formula check leave out the assistant and the merger, so a project with only their host actions on gets no permission-prompt check, and flai check passes a role step flai refuses to start

## Description
The Claude Code check and the formula check leave out the assistant and the merger, so a project with only their host actions on gets no permission-prompt check, and flai check passes a role step flai refuses to start

## Instances

### 2027-01-01T04:09:21Z
Story: S-1134.
Found on S-1134 while the delegate was added to both lists: claudeChecker.consider in flai/internal/serve/claudecheck.go looks at the actions agent, plan, orchestrate, analyze, curate, and delegate, and unstartedBuiltins in flai/internal/formulas/formulas.go names the planner, the orchestrator, the curator, and the delegate. I-0595 is the same omission in documents and command help.

## Remediation

Story S-1229 remediates this issue, created from it at 2027-01-02T09:00:51Z.
