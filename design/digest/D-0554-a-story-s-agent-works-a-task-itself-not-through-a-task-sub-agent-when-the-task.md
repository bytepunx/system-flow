---
id: D-0554
title: A story's agent works a task itself, not through a task sub-agent, when the task is a few lines in a file it has already read, since a hand-off would cost more reading than the edit
kind: decision
sources: [S-0649, S-0650, S-0653, S-0651, S-0652, S-0671, S-0703, S-0779, S-0730, S-0795, S-0819, S-0827, S-0835, S-0848, S-0854, S-0861, S-0906, S-0910, S-0929, S-0931, S-0932, S-0937, S-0934, S-0938, S-0933, S-0936, S-0939, S-0940, S-0942, S-0968, S-0969, S-0970, S-0971, S-0973, S-0972, S-0974, S-0975, S-0977, S-0976, S-0979, S-0988, S-0990, S-0996, S-1016, S-1040, S-1074, S-1072, S-1065, S-1079, S-1075, S-1070, S-1071, S-1080, S-1073, S-1085, S-1081, S-1087, S-1088, S-1049, S-1051, S-1055, S-1089, S-1082, S-1083, S-1093, S-1094, S-1097, S-1103, S-1112, S-1098, S-1101, S-1099, S-1106, S-1100, S-1110, S-1107, S-1109, S-1108, S-1130, S-1132, S-1133, S-1111, S-1144, S-1143, S-1145, S-1146, S-1235, S-1116, S-1114, S-1152, S-1115, S-1160]
topics: [delegation, code, testing]
paths: [design/conventions/delegation.md]
date: 2026-11-10
status: active
absorbed_by: ""
asked_again: []
cited: [S-0942, S-0969, S-0971, S-0973, S-0976, S-0989, S-0997, S-1010, S-1075, S-1082, S-1083, S-1089, S-1094, S-1097, S-1098, S-1099, S-1109, S-1160, TH-1339]
---

# D-0554 A story's agent works a task itself, not through a task sub-agent, when the task is a few lines in a file it has already read, since a hand-off would cost more reading than the edit

`delegation.md` § Tasks worked by sub-agents says to hand each task of the plan to a task sub-agent. Three remediations accepted on 2026-11-10 each worked a task themselves instead, and said why in their narratives' `## Decisions`:

```text
S-0649: T-2834 was worked here, not by a sub-agent: it is one file I had already read, so a hand-off would have been slower (delegation.md).
S-0650: T-2836 worked by the story's agent, not a task sub-agent: one small edit to one test file, quicker done here.
S-0653: T-2849 and T-2851 were worked by the story's agent, not task sub-agents: each is a few lines in files already read while confirming the planner's cause, so a sub-agent would have cost more reading than the edit.
```

Each was a load-dependent test fix whose cause the story's agent had already read while confirming the planner's plan. So a story's agent whose task is a small edit to files already in its context may work it itself, and records the exception in its Decisions as these did. D-0523 is the related case of a fresh sub-agent in place of a fork, and D-0480 the case of work outside the worktree that sub-agents cannot reach.

S-0651 and S-0652, two more load remediations, did the same: "Worked T-2839 and T-2842 myself rather than through task sub-agents: each is a few lines in one test file, quicker here than a hand-off" (S-0651), and "Both fixes are a few lines each, so I worked them myself, not through task sub-agents" (S-0652).

S-0671, an improvement to `scripts/close-out.sh` and flai serve's close-out job across five short tasks, applied it to a whole story, from its Decisions (`wip/archive/agents/S-0671.md`):

```text
Each task is short, so the story's agent works them itself rather than through task sub-agents: a sub-agent would re-read what this session already holds.
```

S-0703, a remediation of I-0267 across three tasks of a few lines each, did the same, from its Decisions (`wip/archive/agents/S-0703.md`):

```text
I work the three tasks myself, with no task sub-agent: each is a few lines in one or two files, so a sub-agent's priming would cost more than the edit.
```

S-0779, a remediation of I-0372 across five planned tasks and three it added, did the same for the whole story, from its Decisions (`wip/archive/agents/S-0779.md`):

```text
The story's agent works the tasks itself rather than through task sub-agents: each is a few lines in files already read, so a sub-agent's priming would cost more than the edit.
```

S-0730, which made flai guard refuse a Write that replaces a work item file whole (ADR-0298), worked two of its four tasks itself, from its Decisions (`wip/archive/agents/S-0730.md`): "T-3319 done by the story's agent, not a sub-agent: about 20 lines, quicker than briefing one (delegation.md, don't delegate what is slower)", and T-3320 "for the same reason". It handed T-3321, the user guide's example, to a task sub-agent and reviewed its diff, so the choice is made task by task.

S-0795, a remediation of I-0369 in two tasks (D-0649), worked both itself, from its Decisions (`wip/archive/agents/S-0795.md`): T-3392 "not a task sub-agent: the change is a few lines in files already read, so a sub-agent would cost more than it saves", and T-3393 because "its loaded runs are hand go test runs (D-0492), and a sub-agent may not run them for the story any more cheaply".

S-0819, which made flai guard forget a foreground sub-agent once its result is in the session transcript (ADR-0315), handed T-3505 and T-3507 to two task sub-agents at once and worked T-3506 itself, from its Decisions (`wip/archive/agents/S-0819.md`):

```text
T-3506 was worked here rather than by a sub-agent: it is about 40 lines on code already reviewed.
```

S-0827, a remediation of I-0327 in three one-line tasks, worked all three itself, from its Decisions (`wip/archive/agents/S-0827.md`):

```text
Each was a one-line change, so I worked them myself rather than through task sub-agents, which would have been slower (delegation.md).
```

S-0835, a remediation of I-0362 in three tasks of one layer each, worked all three itself, from its Decisions (`wip/archive/agents/S-0835.md`):

```text
Worked T-3540, T-3542, and T-3544 myself rather than through task sub-agents: each was a few edits in files already open in this session, so a sub-agent's briefing and re-reading would have cost more than the work.
```

S-0848, a remediation of I-0407 in three tasks, worked its two code tasks itself once it had found the cause, from its Decisions (`wip/archive/agents/S-0848.md`):

```text
Worked T-3615 and T-3616 myself rather than through task sub-agents: once the cause was found each was a few lines, quicker than a briefing.
```

S-0854, which made a passed close-out of a story in review start the orchestrator, worked one of its five tasks itself, from its Decisions (`wip/archive/agents/S-0854.md`):

```text
T-3642 was small and in code already read, so the story's agent made it directly rather than through a sub-agent.
```

S-0861, a remediation of I-0430 (a flai verify panic on an interrupted close-out) in three tasks, worked all three itself, from its Decisions (`wip/archive/agents/S-0861.md`):

```text
Each task is a few lines in a file already read, so the story's agent works them itself rather than through a task sub-agent: priming one would cost more than the task.
```

S-0906, a remediation of I-0403 in three tasks, worked all three itself, from its Decisions (`wip/archive/agents/S-0906.md`):

```text
Worked each task here rather than through task sub-agents: each is a few lines in files already read, so a sub-agent would cost more than it saves.
```

S-0910, which made flai serve tell the dashboard when a state's runs job starts, wrote its ADR task itself and handed its two code tasks to sub-agents, from its Decisions (`wip/archive/agents/S-0910.md`):

```text
T-3897's ADR is ADR-0355, written by the story's agent rather than a sub-agent: it is the story's one decision and was quicker to write than to brief.
```

S-0929, which made no thread open on a finished item (ADR-0365) in four tasks of three layers, worked all four itself, from its Decisions (`wip/archive/agents/S-0929.md`): "One agent works them all in turn: the edits are short and the code they touch is already read."

S-0931, which kept the comments of a list `flai manifest set` writes, worked its three tasks itself, one after the other, from its Decisions (`wip/archive/agents/S-0931.md`): "The agent works them itself: each is short and it holds the code already, so a sub-agent would be slower (delegation.md)."

S-0932, a remediation of I-0466 in three tasks, worked all three itself, from its Decisions (`wip/archive/agents/S-0932.md`): "All three are short, so the story's agent works them itself rather than handing them to task sub-agents."

S-0937, a remediation of I-0455 in two tasks of two layers, worked both itself, from its Decisions (`wip/archive/agents/S-0937.md`): "Both are a few lines, so the story's agent works them itself rather than through sub-agents."

S-0934, a remediation of I-0457 in four tasks of three layers, worked all four itself, from its Decisions (`wip/archive/agents/S-0934.md`): "I work them myself, one at a time: each is a short edit of files already read, so a sub-agent would cost more than it saves."

S-0938, a remediation of I-0459 in four tasks of three layers, worked all four itself, from its Decisions (`wip/archive/agents/S-0938.md`): "each is a few lines in files it has already read, so a hand-off costs more than it saves."

S-0933, a remediation of I-0456 in four tasks of four layers, worked all four itself, from its Decisions (`wip/archive/agents/S-0933.md`): "The story's agent works all four itself: the code is read already and each task is small."

S-0936, a remediation of I-0464 in two tasks of two layers, worked both itself, from its Decisions (`wip/archive/agents/S-0936.md`): "Both are short, so the story's agent works them itself rather than a sub-agent."

S-0939, a remediation of I-0465 in four tasks of four layers, worked all four itself, from its Decisions (`wip/archive/agents/S-0939.md`): "they share one design and the same two files, so a sub-agent would only read them again."

S-0940, which made flai serve start the planner for the unplanned backlog (ADR-0366), worked T-3954 and T-3955 itself, one after the other, from its Decisions (`wip/archive/agents/S-0940.md`): "worked by the story's agent, since both are short."

S-0942, which made an open dashboard tab reload itself from a new build, worked all four of its tasks itself and cited this entry, from its Decisions (`wip/archive/agents/S-0942.md`): "each is a few dozen lines in files already read (D-0554)."

S-0968, which gave `orchestration.schedule` a frequency and added `orchestration.quiet_hours` (ADR-0378) in five tasks of three layers across flai and flaiover, worked all five itself, from its Decisions (`wip/archive/agents/S-0968.md`): "One agent works them in turn, with no sub-agents, since the code to change was already read in one context."

S-0969, which made the move to review refuse a criterion neither ticked nor waived (ADR-0379), worked all six of its tasks itself and cited this entry, from its Decisions (`wip/archive/agents/S-0969.md`). It had planned to hand T-4105, the dashboard's task, to a sub-agent, and gave a second reason for not doing so: "foreground sub-agents run one after another with it, so handing it over saved no time (D-0554)."

S-0970, which gave the operator's assistant its permissions (ADR-0380) in four tasks of one layer each, worked all four itself, from its Decisions (`wip/archive/agents/S-0970.md`): "The story's agent works them itself, since each rests on what was read for the one before." Its tasks were not a few lines each: the reason was the reading they share, as for S-0939.

S-0971, which gave the board a search box, worked both of its tasks itself and cited this entry, from its Decisions (`wip/archive/agents/S-0971.md`): "their files were read while planning, so a hand-off would cost more reading than the edit (D-0554)."

S-0973, which let the operator's assistant clone and import a repository (ADR-0381) in four tasks of one layer each, worked all four itself and cited this entry, from its Decisions (`wip/archive/agents/S-0973.md`): "they run one after the other over files this session has already read."

S-0972, which let the operator's assistant write files from shell commands while its `run_commands` permission is on (ADR-0382) in four tasks of one layer each, worked all four itself, from its Decisions (`wip/archive/agents/S-0972.md`): "each is short, and the review of the plan had already read the code they change."

S-0974, which let the operator's assistant publish this project and push other repositories (ADR-0383) in four tasks of one layer each, worked all four itself, from its Decisions (`wip/archive/agents/S-0974.md`): "None can run beside another, so the story's agent works them itself." Here the reason was the order of the tasks, each waiting for the one before, not their size.

S-0975, which made each turn of the assistant follow its current role file and permissions (ADR-0384) in five tasks of four layers, worked all five itself, from its Decisions (`wip/archive/agents/S-0975.md`): "each is short, and all rest on the one choice", the fix its first task chose by a trial.

S-0977, which wrote down that the operator works through flaiover (ADR-0385) in six tasks of two layers, worked the four tasks of its second layer itself and gave only the search of T-4138 to explorers, from its Decisions (`wip/archive/agents/S-0977.md`): "The layer 2 tasks are a few sentences each in files already read, so the story's agent writes them itself rather than handing each to a sub-agent."

S-0976, which let the operator's assistant commit, tag, and publish a package in other repositories (ADR-0386) in seven tasks of five layers, split the work and cited this entry, from its Decisions (`wip/archive/agents/S-0976.md`): "T-4135 and T-4136 were worked by the story's agent, each alone in its layer over files already read (D-0554); layers 2 and 3 went to task sub-agents."

S-0979, a remediation of I-0498 in three tasks of three layers, worked all three itself, from its Decisions (`wip/archive/agents/S-0979.md`): "each is a few lines in files it had already read, so a brief would cost more than the edit (delegation.md, do not delegate when it is slower)."

S-0988, which added `flai touches suggest --refs` (I-0469) in five tasks of four layers, worked its first two layers itself and handed the third to task sub-agents, from its Decisions (`wip/archive/agents/S-0988.md`):

```text
T-4188 and T-4189 are worked by the story's agent directly, being short and sequential in code already read; T-4190 and T-4191 go to task sub-agents in one layer.
```

S-0990, a remediation of I-0471 in five tasks of four layers, wrote its ADR task itself, as S-0910 did, from its Decisions (`wip/archive/agents/S-0990.md`):

```text
T-4177, the ADR, is written by the story's agent itself rather than a sub-agent: it is the story's decision, and it is short.
```

S-1016, which added `flai upgrade diff`, wrote its last task, the documents, itself, from its Decisions (`wip/archive/agents/S-1016.md`):

```text
T-4317 was written by the story's agent, not a sub-agent: three short subsections faster to write than to brief.
```

S-1040, which moved the host-wide checks list from the dashboard, did its last task, the documents, itself, from its Decisions (`wip/archive/agents/S-1040.md`):

```text
T-4430 was done in the main session, not by a sub-agent: four small doc and help edits and a script regeneration.
```

S-1074, a remediation of I-0565 in four tasks of two layers, worked all four itself though the first layer held three tasks with no path in common, from its Decisions (`wip/archive/agents/S-1074.md`): "each is a few lines it has already read and a sub-agent would cost more than it saves."

S-1072, a remediation of I-0563, wrote its last task, the documents, itself, from its Decisions (`wip/archive/agents/S-1072.md`): "the text states what its review of the other tasks had just established, and a brief would have been that text."

S-1079, a remediation of I-0539 in three tasks of two layers, worked all three itself, from its Decisions (`wip/archive/agents/S-1079.md`): "each is one small change, smaller than its hand-over."

S-1075, a remediation of I-0556 in eight tasks of six layers, worked all of them itself and cited this entry, from its Decisions (`wip/archive/agents/S-1075.md`): "I had read the files they touch, and each is short (D-0554)."

S-1070 gave its ADR task, T-4577, to itself as S-0910 and S-0990 did, from its Decisions (`wip/archive/agents/S-1070.md`): "T-4577 is worked by the story's agent, as it is a decision."

S-1071, a remediation of I-0562, planned its five tasks in three layers and worked them itself, from its Decisions (`wip/archive/agents/S-1071.md`): "without sub-agents, since each is small and it holds the code."

S-1080, a remediation of I-0543 in two tasks of two layers, worked both itself, from its Decisions (`wip/archive/agents/S-1080.md`): "each is smaller than its hand-over."

S-1073, a remediation of I-0564 in four tasks of four layers, worked all four itself, from its Decisions (`wip/archive/agents/S-1073.md`): "each is a short edit of files its context already holds, so a hand-over would be slower (delegation.md, don't delegate if it's slower)."

S-1085, which took the integration tier out of the close-out (ADR-0411) in four tasks of three layers, worked all four itself, though two of them shared no path, from its Decisions (`wip/archive/agents/S-1085.md`): "the files they need were already in its context."

S-1081, which made a reply its owner's run did not read start the owner again (ADR-0412) in six tasks of four layers, worked all six itself, one after another, from its Decisions (`wip/archive/agents/S-1081.md`): "each is a few lines in files it has already read."

S-1087, which made flai guard judge the files that code and programs write (ADR-0414) in seven tasks of seven layers, worked all seven itself. Its reason was the shared reading, not the size of the edits, from its Decisions (`wip/archive/agents/S-1087.md`): "they run in sequence, and one reading of the guard package serves all of them."

S-1088, a remediation of I-0513 in three tasks of two layers, worked all three itself, one after the other, though the first two shared no file, from its Decisions (`wip/archive/agents/S-1088.md`): "each is a few sentences and one small test, less than a sub-agent's brief would cost."

S-1049, which made three flaiover renderers link artifact IDs, worked the task it added, T-4695, itself, from its Decisions (`wip/archive/agents/S-1049.md`): "Did it myself, one function already read." It handed T-4460 to a sub-agent. S-1051 wrote its documents task, T-4468, itself, from its log (`wip/archive/agents/S-1051.md`): "quicker than a sub-agent for two paragraphs."

S-1055, which linked the item IDs in the charts page's tables, worked its one task, T-4479, itself, from its Decisions (`wip/archive/agents/S-1055.md`): "it is one page whose code was already read."

S-1089, which made a close-out after a new commit run again only the tiers that commit selects (ADR-0415), worked its six tasks of six layers itself and cited this entry, from its Decisions (`wip/archive/agents/S-1089.md`): "the tasks are one after another in the same few functions, already read here, so a hand-over would cost more than it saves."

S-1082, which linked the artifact IDs in the review page's texts, worked its three tasks of three layers itself and cited this entry, from its Decisions (`wip/archive/agents/S-1082.md`): "each is a set of small edits to one large file already read here."

S-1083, which linked the artifact IDs in nine more flaiover components and pages, worked its three tasks of three layers itself and cited this entry, from its Decisions (`wip/archive/agents/S-1083.md`): "each is a few lines per component, and I have read every file it changes (D-0554)."

S-1093, which confirmed a fix already on main and closed I-0577, worked its one task, T-4713, itself, from its Decisions (`wip/archive/agents/S-1093.md`): "it was three short test runs and one command."

S-1094, which had a story blocked until a date give up its lane (ADR-0418), worked its five tasks of four layers itself and cited this entry, though its first two shared no file, from its Decisions (`wip/archive/agents/S-1094.md`): "each is a small change in files I had read for the ADR, and the later three run one at a time."

S-1097, which made the validating lane check a story with the flai its branch builds (ADR-0419), worked its three tasks of two layers itself and cited this entry, from its Decisions (`wip/archive/agents/S-1097.md`): "each is short, and the code they need was read while the plan was reviewed."

S-1103, which made flai's markdown lint follow markdownlint-cli2's choice of rules file (I-0603), worked its three tasks of two layers itself, one at a time, from its Decisions (`wip/archive/agents/S-1103.md`): "each is short, and its context already holds the code and the documents they change."

S-1112, a remediation of I-0600 in three tasks of two layers, worked all three itself, though the first two shared no path, from its Decisions (`wip/archive/agents/S-1112.md`): "each is one known file and a few lines, quicker done than handed over."

S-1098, a remediation of I-0587 in four tasks of three layers, worked its two code tasks itself and cited this entry, from its Decisions (`wip/archive/agents/S-1098.md`): "their files were read while reviewing the plan, so a hand-off would read them again (D-0554)." It had planned to hand T-4739, the documents, to a sub-agent, and then wrote them itself: "the passages to change are five short ones, and the code they describe was just written here."

S-1101, a remediation of I-0528 (ADR-0423) in three tasks of two layers, worked all three itself, though the last two shared no file, from its Decisions (`wip/archive/agents/S-1101.md`): "I work all three myself, since the code is already read."

S-1099, a remediation of I-0561 (ADR-0424) in four tasks of two layers, worked all four itself, one after the other, though the first two shared no file, and cited this entry, from its Decisions (`wip/archive/agents/S-1099.md`): "the code they change was read to review the plan (D-0554)."

S-1106, a remediation of I-0598 in two tasks of two layers, worked both itself, from its Decisions (`wip/archive/agents/S-1106.md`): "each is a few edits in files already read."

S-1100, a remediation of I-0571 (ADR-0420) in four tasks of three layers, worked all four itself, though the last two shared no file, from its Decisions (`wip/archive/agents/S-1100.md`): "it had read the few files they change while reviewing the plan."

S-1110, a remediation of I-0541 in three tasks of two layers, worked both its code tasks itself, one after the other, though they shared no file or Go package, from its Decisions (`wip/archive/agents/S-1110.md`): "each is one small test helper in files already read, shorter than briefing and reviewing a sub-agent."

S-1107, a remediation of I-0605 and I-0613 (ADR-0425) in three tasks of three layers, worked all three itself, one after the other, from its Decisions (`wip/archive/agents/S-1107.md`): "Each is short, so I work them myself, one after the other."

S-1109, a remediation of I-0518 (ADR-0427) in four tasks of three layers, worked all four itself and cited this entry, though the middle two shared no file, from its Decisions (`wip/archive/agents/S-1109.md`): "they are small and share the parser's new field, so a brief for each would cost more than the edits (D-0554)."

S-1108, a remediation of I-0504 in two tasks of two layers, worked both itself, from its Decisions (`wip/archive/agents/S-1108.md`): "Both are short, so the story's agent worked them itself, with no task sub-agent."

S-1130, a remediation of I-0614 (ADR-0432) in four tasks of three layers, worked all four itself, though the first two shared no file, from its Decisions (`wip/archive/agents/S-1130.md`): "each is small, and all but T-4860 are in one Go package, where parallel tasks collide" (D-0690).

S-1132, which made a flaky test of `flai/internal/ask` write its recommendation in one write, worked its one task, T-4870, itself, from its Decisions (`wip/archive/agents/S-1132.md`): "the change is one call in one test. The story's agent worked it itself, since that was quicker than a task sub-agent."

S-1133, which made a guard link test pass on macOS, worked its one task, T-4871, itself, from its Decisions (`wip/archive/agents/S-1133.md`): "a few lines of one table are quicker than briefing a sub-agent."

S-1111, a remediation of I-0599 (ADR-0437) in four tasks of three layers, worked all four itself, though the middle two shared no file, from its Decisions (`wip/archive/agents/S-1111.md`): "Each is short, so the story's agent works them itself, one at a time, rather than handing them to sub-agents that would start cold."

S-1144, a remediation of I-0555 in two tasks of two layers, worked its code task, T-4950, itself, from its Decisions (`wip/archive/agents/S-1144.md`): "four files it had already read."

S-1143, which added the overrule rate to `flai stats` in four tasks of three layers, handed its two code tasks of layer 2 to a sub-agent each and worked T-4948 itself, from its Decisions (`wip/archive/agents/S-1143.md`): "one small function and prose over context it already holds."

S-1145 and S-1146, two remediations of a test that fails now and then, each in two tasks, worked both tasks themselves. S-1145 gives the reason in its Decisions (`wip/archive/agents/S-1145.md`): "Both are short, so the story's agent works them itself rather than through task sub-agents." S-1146 says the same.

S-1235, a remediation of three Go tests in four tasks, worked them all itself, from its Decisions (`wip/archive/agents/S-1235.md`): "each is an edit of a few lines in one file it had already read."

S-1116 and S-1114, two stories of E-0047 that write only documents, in five tasks and three, worked every task themselves for a reason beyond size: the text had to hold together. From their Decisions: "each task is short, and its findings have to be held together in one context" (`wip/archive/agents/S-1116.md`), and "they are short edits of files already read for the story, and the wording has to stay one voice across them" (`wip/archive/agents/S-1114.md`). S-1116 handed out only the reading of sources and its trial's fresh writers, readers, and marker.

S-1152, a remediation of I-0632 in two tasks of two layers, worked its code task, T-4993, itself, from its Decisions (`wip/archive/agents/S-1152.md`): "the change is two small test files it had already read."

S-1115, which added the cold reader in five tasks of three layers, worked the second layer itself, though its three tasks shared no file, from its Decisions (`wip/archive/agents/S-1115.md`): "it has already read every passage the three tasks change, so a sub-agent would only read them again."

S-1160, a remediation of I-0584 in three tasks of three layers, worked all three itself, from its Decisions (`wip/archive/agents/S-1160.md`): "all three are edits to one test file already read and an issue's close."

Sources: S-1160, S-1115, S-1152, S-1114, S-1116, S-1235, S-1145, S-1146, S-1143, S-1144, S-1111, S-1133, S-1132, S-1130, S-1108, S-1109, S-1107, S-1110, S-1100, S-1106, S-1099, S-1101, S-1098, S-1112, S-1103, S-1097, S-1094, S-1093, S-1083, S-1082, S-1089, S-1055, S-1051, S-1049, S-1088, S-1087, S-1081, S-1085, S-1073, S-1080, S-1071, S-1070, S-1075, S-1079, S-0649, S-0650, S-0653, S-0651, S-0652, S-0671, S-0703, S-0779, S-0730, S-0795, S-0819, S-0827, S-0835, S-0848, S-0854, S-0861, S-0906, S-0910, S-0929, S-0931, S-0932, S-0937, S-0934, S-0938, S-0933, S-0936, S-0939, S-0940, S-0942, S-0968, S-0969, S-0970, S-0971, S-0973, S-0972, S-0974, S-0975, S-0977, S-0976, S-0979, S-0988, S-0990, S-0996, S-1016, S-1040, S-1074, S-1072 (`wip/archive/agents/<story>.md`, Decisions).
