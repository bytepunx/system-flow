---
id: D-0738
title: A test main itself fails that would stop a story's close-out, and that takes minutes to fix, is fixed in a task on that story's branch with its issue recorded, not in a story of its own
kind: decision
sources: [S-0902, T-3937, I-0464, S-0936]
topics: [planning, testing, code]
paths: [flai/internal/agentimage/layer_test.go]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: [S-0936]
---

# D-0738 A test main itself fails that would stop a story's close-out, and that takes minutes to fix, is fixed in a task on that story's branch with its issue recorded, not in a story of its own

S-0902's close-out met a test that main itself failed. S-0905's acceptance had left `TestLayerGivesTheArgumentsScriptsAgentImageGives` failing on main (I-0464), and every close-out that ran it would stop there. S-0902's agent recorded the issue and fixed the test in a task of its own story, T-3937. From its narrative's Decisions (`wip/archive/agents/S-0902.md`):

```text
S-0905's acceptance left TestLayerGivesTheArgumentsScriptsAgentImageGives failing on main (I-0464), which would stop this story's close-out, so T-3937 fixes the test on this branch. It is a five-minute fix, so it is a task here rather than a story of its own.
```

The story then closed out and was accepted with the fix. Its narrative left the operator to choose at acceptance whether I-0464 still needed a story of its own. It got one, S-0936, which found the fix on main at fd8d6e9df, made the test fail naming both files if pnpm's pin moves again, and closed I-0464.

So a story's agent whose close-out stops only on a small failure of main's own records the issue and fixes it in a task on its branch. A failure whose fix is larger, or outside the story's scope, goes to a story of its own made from the issue, and the story waits for that fix on main, as the operator answered on TH-0804 (D-0462).

Sources: S-0902 (T-3937), I-0464, S-0936 (`wip/archive/agents/S-0936.md`, Decisions).
