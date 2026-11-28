---
id: D-0682
title: design/conventions/strategic-agents.md is at conventions.length, 120 lines, so a new rule for the planner goes into a convention with no roles, such as documentation.md's project additions, which the planner reads too
kind: decision
sources: [S-0856, T-3635]
topics: [planning, documentation]
paths: [design/conventions/strategic-agents.md, design/conventions/documentation.md]
date: 2026-11-28
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0682 design/conventions/strategic-agents.md is at conventions.length, 120 lines, so a new rule for the planner goes into a convention with no roles, such as documentation.md's project additions, which the planner reads too

S-0856's task T-3635 had to tell the planner to give each sibling story of one design or docs document its own section to write. A bullet under `## Project additions` of `design/conventions/strategic-agents.md` took that file to 121 lines, past the `conventions.length` limit of 120 that `flai check` enforces (`design/system/conventions.md`).

The decision, from S-0856's narrative (`wip/archive/agents/S-0856.md`):

```text
T-3635: the planner's rule went into documentation.md's project addition, not
strategic-agents.md. That bullet took strategic-agents.md to 121 lines, past
conventions.length (120). documentation.md has no roles, so the planner reads
it too (ADR-0068).
```

A later story that adds a rule for a strategic role checks the length of `strategic-agents.md` first. When the rule would take it past 120 lines, it goes into a convention whose `roles` are empty, which every role reads (ADR-0068). A convention's baseline front matter, such as `documentation.md`'s `updated`, stays as the template has it.
