---
id: I-0664
title: agent.stream answers the assistant's newest turn to any agent, also while the assistant is off, which ADR-0374 rules out
class: defect
status: open
count: 1
first_reported: 2027-01-02T12:58:33Z
last_reported: 2027-01-02T12:58:33Z
updated: 2027-01-02T12:58:33Z
---

# I-0664 agent.stream answers the assistant's newest turn to any agent, also while the assistant is off, which ADR-0374 rules out

## Description
agent.stream answers the assistant's newest turn to any agent, also while the assistant is off, which ADR-0374 rules out

## Instances

### 2027-01-02T12:58:33Z
Story: S-1176.
Found by the planner of S-1176 and read in the code, not tried. agent.stream is on guard.HostAPIReads, the reads any agent may make. Its role parameter takes the name of any role the project runs, and roleRuns in flai/internal/serve/agents_state.go answers the assistant's runs for the role assistant, without asking whether the assistant may run. So any agent can read the operator's newest conversation turn, also with the assistant host action off. ADR-0374 says that no agent reads the operator's conversations, and that they are answered only while the assistant is on. S-1176 leaves it as it is, and its ADR names the gap. A possible fix, once S-1176 is done: agent.stream refuses the role assistant, and the Assistant page follows its run through log.entries, the read S-1176 adds.

## Remediation
