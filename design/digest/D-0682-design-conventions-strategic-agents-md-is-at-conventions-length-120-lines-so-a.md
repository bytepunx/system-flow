---
id: D-0682
title: design/conventions/strategic-agents.md is at conventions.length, 120 lines, so a new rule for the planner goes into a convention with no roles, such as documentation.md's project additions, which the planner reads too
kind: decision
sources: [S-0856, T-3635, S-0852, S-0962, S-1061, T-4512, S-1065, T-4535, S-1088]
topics: [planning, documentation, orchestration, conventions]
paths: [design/conventions/strategic-agents.md, design/conventions/documentation.md, template/root/design/conventions/strategic-agents.md]
date: 2026-11-28
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-1065, S-1088, T-4678]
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

S-0852 met the same limit with a baseline rule for the orchestrator, which it could not move to another convention. From its narrative (`wip/archive/agents/S-0852.md`, Decisions):

```text
Convention length: the keep bullet in strategic-agents.md was folded into
step 4 of Accepting a story so the file stays at 120 lines
(conventions.length).
```

A later story that adds a rule for a strategic role checks the length of `strategic-agents.md` first. When the rule would take it past 120 lines, it folds the rule into the existing bullet or step it belongs to, in both copies of the convention, or, for a project rule, puts it in a convention whose `roles` are empty, which every role reads (ADR-0068). A convention's baseline front matter, such as `documentation.md`'s `updated`, stays as the template has it.

S-0962 met it again with the planner's cost of delay rule and folded it in the same way. From its narrative's Decisions (`wip/archive/agents/S-0962.md`):

```text
T-4092: the planner's cost of delay rule joins the enrichment bullet in
strategic-agents.md rather than a bullet of its own, keeping the convention
within conventions.length's 120 lines.
```

S-1061 did the same with a rule for the orchestrator. From its narrative's Decisions (`wip/archive/agents/S-1061.md`):

> T-4512's rule is two sentences at the end of item 4 of Accepting a story, not a bullet of its own as the task said: a bullet took both copies of strategic-agents.md to 121 lines, over the conventions.length limit of 120.

S-1065 cited this entry and folded two rules in the same way, where T-4535 had asked for new bullets: the planner's into the task-drafting bullet of As the planner, and the orchestrator's into steps 1 and 4 of Accepting a story. It also spelled its rule out in place of a link. From its narrative's Decisions (`wip/archive/agents/S-1065.md`):

> The planner and the orchestrator do not read code-quality.md (its roles are story, verify, analyze), so the planner's rule in strategic-agents.md and the role file lists the failure cases inline rather than pointing to code-quality.md.

So a rule for a strategic role does not rest on a convention whose `roles` leave that role out.

S-1088 cited this entry when it named the assistant and the merger in the convention: it widened the first rule and added no bullet. From its narrative's Decisions (`wip/archive/agents/S-1088.md`): "The file stays at 120 lines (D-0682)."

Sources: S-1088, S-0856, T-3635, S-0852, S-0962, S-1061, T-4512, S-1065, T-4535.
