---
id: D-0738
title: A test main itself fails that would stop a story's close-out, and that takes minutes to fix, is fixed in a task on that story's branch with its issue recorded, not in a story of its own
kind: decision
sources: [S-0902, T-3937, I-0464, S-0936, S-1065, TH-1719, I-0577, S-1079, I-0578, S-1071, I-0576, S-1070, S-1080, I-0584, S-1078, S-1093, S-1095, T-4758, TH-1782, I-0603, I-0605, S-1094, I-0604, S-1107, I-0613, S-1146, I-0655]
topics: [planning, testing, code]
paths: [flai/internal/agentimage/layer_test.go, flai/internal/serve/agents_restart_test.go]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: [S-0936, S-1065, S-1095, T-4758, TH-1719]
---

# D-0738 A test main itself fails that would stop a story's close-out, and that takes minutes to fix, is fixed in a task on that story's branch with its issue recorded, not in a story of its own

S-0902's close-out met a test that main itself failed. S-0905's acceptance had left `TestLayerGivesTheArgumentsScriptsAgentImageGives` failing on main (I-0464), and every close-out that ran it would stop there. S-0902's agent recorded the issue and fixed the test in a task of its own story, T-3937. From its narrative's Decisions (`wip/archive/agents/S-0902.md`):

```text
S-0905's acceptance left TestLayerGivesTheArgumentsScriptsAgentImageGives failing on main (I-0464), which would stop this story's close-out, so T-3937 fixes the test on this branch. It is a five-minute fix, so it is a task here rather than a story of its own.
```

The story then closed out and was accepted with the fix. Its narrative left the operator to choose at acceptance whether I-0464 still needed a story of its own. It got one, S-0936, which found the fix on main at fd8d6e9df, made the test fail naming both files if pnpm's pin moves again, and closed I-0464.

So a story's agent whose close-out stops only on a small failure of main's own records the issue and fixes it in a task on its branch. A failure whose fix is larger, or outside the story's scope, goes to a story of its own made from the issue, and the story waits for that fix on main, as the operator answered on TH-0804 (D-0462).

S-1065 met the larger kind, in a test that passes some runs and fails others. Two tests in `flai/internal/serve/agents_restart_test.go` (I-0577) stopped two of its first three runs, though it changes nothing under `flai/internal/serve`. The operator sent it back on TH-1719: "tests must pass before being approved". The orchestrator, citing this entry, answered there at 2026-12-29T18:44:09Z:

> **Answer: do not fix the race in S-1065.** It gets a story of its own from I-0577, as you recommend. S-1065 goes back to review only once every tier has passed at its head, as alex asked.

So for such a test the agent bumps the issue, closes out once more, and moves the story to review only when every tier passed at its head, with nothing committed after it. Had the run stopped on either test again, the agent was to make the story from I-0577 and stay in progress until the fix was on main. The run passed, and S-1065 was accepted with I-0577 open.

S-1079 met the same test while I-0577 was open. It failed on every `go test` run by hand on `flai/internal/serve`, with main's sources too, and passed in `flai test` and in both close-outs. The agent recorded I-0578, then closed it as a duplicate and bumped I-0577, since the close-outs' failures show that the shell of a story's agent is not the cause.

S-1071 met the same two tests and found the cause, so there it was the small kind. `replyOnFinding`, their helper, dated the operator's reply one second ahead, and a stub run that ended within that second was started again. The tests failed on main in 11 of 12 runs. S-1071 recorded I-0576 and changed the helper alone, to wait until the reply's time has come. From its Decisions (`wip/archive/agents/S-1071.md`): "this story's close-out could not pass without it. Only the test changes." S-1070 took the same fix on its branch (I-0577). So did S-1078, before either was on main: `replyOnFinding` "gets S-1071's 93e14b2 byte for byte, as S-1075 carries it too: without it I-0577 stops this story's close-out" (`wip/archive/agents/S-1078.md`, Decisions). So a fix another open story already carries is taken as it is, not written a second way.

S-1080 left one alone. Its close-out stopped once on two tests of `flaiover/src/lib/server/agent.test.ts` that fail under load, and a later close-out passed. It recorded the issue, now I-0584, and did not fix it: "S-1080's work is I-0543's, and the file is outside its touches" (`wip/archive/agents/S-1080.md`, Decisions).

S-1093 was the story of its own made from I-0577, and found the fix on main already, as `d66f48bfc`, since S-1075. It changed no code and wrote no new test, since "the two tests I-0577 names are the reproduction". It showed them failing without the wait and passing with it (D-0492), then closed I-0577 (`wip/archive/agents/S-1093.md`, Decisions). So once a fix has landed inside another story, the issue's own story confirms it and closes the issue, as S-0936 did for I-0464.

S-1095 met the small kind in a markdown lint, not a test, and in the validating lane, not the close-out. I-0603, an issue committed straight to main, held file patterns with bare asterisks (MD037). The smoke suite lints the whole repository, so the validate job stopped there and flai sent S-1095 back on TH-1782, with nothing of its own wrong. T-4758 put the patterns in code spans on the branch: "main's own and a one-line fix" (`wip/archive/agents/S-1095.md`, Decisions). The agent recorded the cause as I-0605: `flai issue new` and `bump` did not lint what they wrote. S-1107 has since fixed it, with I-0613: `flai issue new`, `bump`, and `close` refuse text the project's markdown lint rejects ([ADR-0425](../adrs/0425-flai-issue-new-bump-and-close-refuse-an-issue-whose-markdown-the-project-s-lint.md)). An issue edited by hand can still bring such an error to main.

S-1094 met the same lint error in I-0603 while S-1095 was open, and left it out, since the branch of S-1095 held the fix. It named the risk in its Decisions (`wip/archive/agents/S-1094.md`): "If this story enters validate before S-1095 lands, the lane's lint stops on it." S-1095 landed first. So a fix another open story carries may also be left to that story, when it will land first. S-1094 also left alone a test of `sendback`, a package it does not change, that failed once under load in `flai test race`. It passed 5 of 5 alone under `-race`, and is recorded as I-0604.

S-1146 left one alone as S-1080 did. Its close-out stopped once on two tests of `HostProcesses.svelte.test.ts` that fail under load, a file it does not change, and the next close-out passed. It recorded them as I-0655 and left the operator to choose at acceptance whether the issue becomes a story (`wip/archive/agents/S-1146.md`, Decisions). The fault was of the same kind as the one S-1146 was fixing in `HostPanel.svelte.test.ts`, and that did not bring it into the story.

Sources: S-1146 (`wip/archive/agents/S-1146.md`, Decisions), I-0655, S-1107, I-0613, S-1094 (`wip/archive/agents/S-1094.md`, Decisions), I-0604, S-1095 (`wip/archive/agents/S-1095.md`, Decisions), T-4758, TH-1782, I-0603, I-0605, S-1093 (`wip/archive/agents/S-1093.md`, Decisions), S-1078 (`wip/archive/agents/S-1078.md`, Decisions), S-1071, I-0576, S-1070, S-1080, I-0584, S-1079 (`wip/archive/agents/S-1079.md`, Decisions), I-0578, S-0902 (T-3937), I-0464, S-0936 (`wip/archive/agents/S-0936.md`, Decisions), S-1065 (`wip/archive/agents/S-1065.md`, Decisions), TH-1719, I-0577.
