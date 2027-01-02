---
id: T-4841
type: task
nature: improvement
title: The rules that moved and the time of mcpserver's tests go into code-domains.md
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:59Z
updated: 2027-01-02T09:54:12Z
transitions: []
stream: S-1125
tags: [cli]
touches: [design/system/code-domains.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, design/system/kluster.md, design/system/workflow.md, design/system/agent-coordination.md]
after: [T-4840]
---
# T-4841 The rules that moved and the time of mcpserver's tests go into code-domains.md

## Work

Criterion 6. Its place in the plan: last, since it says what the others gave.

Write in the section on `mcpserver` in `code-domains.md` which rules moved and where each is now. Take the time of its short tests as the baseline was taken, with `scripts/test-cost.sh`, and give it before and after, with the target. Update what `flai-cli.md` says of the packages that gained a rule.

If the time misses its target, say why in the section. The rules are judged by where they are, and not by time.

## Done when

- The section has each rule and its place, both times, the target, and the command.
- No design or docs line names a function in a file it has left.
- `flai check --strict` and the markdown lint pass.

## Notes

Rewritten by planner-E-0048 on 2027-01-02, and completed the same day by planner-S-1125.

- **The target for the time** is 10 s less than the 32 s of 2026-12-31. The tests that hold a wait took about 40% of it, 13 s, and those that build flai 9%, 3 s. T-4851 makes both quick.
- **Take both times in one session on one host:** the time before on the commit the story starts from, and the time after on its head. Other stories add tests to `mcpserver` in between, and the host's load changes the time. `scripts/test-cost.sh` runs the whole module, at 10 to 20 minutes a run.
- **Two things can make the target miss.** A test that sleeps leaves the processor to the one beside it, so ending the sleep can save less than it lasted. T-4852's test is new, and its time counts against the target. Say how much each took.
- **`flaiover-dashboard.md`** lists functions of `mcpserver` by file and line, such as `issues.go`, `queue.go`, and `server.go`. Correct the rows whose code moved.
- **Other documents that name what may move:** `kluster.md` and `workflow.md` name `mcpserver.ReviewKluster`, `agent-coordination.md` names `mcpserver/work.go` for the story an idle agent is given, and `flai-cli.md` names `mcpserver.RefuseDecision`. ADRs stay as they are.
