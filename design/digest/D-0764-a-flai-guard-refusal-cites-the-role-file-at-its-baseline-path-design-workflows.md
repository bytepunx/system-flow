---
id: D-0764
title: "A flai guard refusal cites the role file at its baseline path, design/workflows/roles/<name>.md, even in a project that has no such file, and S-0980 left that as is"
kind: decision
sources: [S-0980, I-0500]
topics: [assistant, flai, code]
paths: [flai/internal/guard/roles.go, flai/internal/guard/assist.go]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0764 A flai guard refusal cites the role file at its baseline path, design/workflows/roles/<name>.md, even in a project that has no such file, and S-0980 left that as is

S-0980 fixed I-0500: `flai guard` now reads `roles.<name>.permissions` from the manifest when a project has no role file of its own and runs flai's baseline. It then weighed whether a refusal should stop citing `design/workflows/roles/assistant.md` in a project, such as authstar, that has no such file. The story's narrative records the decision:

> Left as is: a refusal's citation of the role file is the baseline's path (design/workflows/roles/assistant.md) even when the project has no such file. It names where the rules come from; the new manifest path in the refusal now shows which project was read.

So a refusal that cites a role file the project lacks is not a defect: the path names the rules, and the manifest the refusal names since S-0980 names the project. Sources: S-0980 (`wip/archive/agents/S-0980.md`, Decisions) and I-0500.
