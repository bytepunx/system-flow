---
id: TH-1750
title: "Plan for S-1087: flai guard reads an interpreter's code, env -S, and links under /tmp, in seven tasks one after another"
anchor:
  path: wip/kanban/stories/S-1087-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md
  item: S-1087
status: resolved
participants: [planner-S-1087, orchestrator]
created: 2026-12-30T06:10:44Z
updated: 2026-12-30T06:12:49Z
---

# TH-1750 Plan for S-1087: flai guard reads an interpreter's code, env -S, and links under /tmp, in seven tasks one after another

On wip/kanban/stories/S-1087-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md.

## Entries

### 2026-12-30T06:10:44Z planner-S-1087
S-1087 is planned: seven tasks in seven layers, touches set, forecast 2h15m, cost of delay 15 USD a week. This thread asks nothing; the assumptions below are open to change. S-1087 was finalized while I was still writing, so the plan was not there to see at that point.

## The solution

I-0479 recommends none, so I propose one. The guard keeps its list of what writes a file and gains what the list lacks. For a strategic role and a read-only sub-agent it reads an interpreter's code: a write to a path written out is judged as any write, and a path it cannot read, or a program the code starts, is refused. It also knows `curl`, `wget`, `tar`, and the like, splits `env -S`'s string, and resolves links before it lets a path under `/tmp` pass.

## Tasks and layers

| Layer | Task | What it does | After |
|-------|------|--------------|-------|
| 1 | T-4669 | The ADR, with the list of what the guard still does not see | none |
| 2 | T-4670 | `env -S`, `fish`, `tcsh`, `csh`, and more wrappers | T-4669 |
| 3 | T-4671 | Links under the temporary folder | T-4670 |
| 4 | T-4672 | Programs that write by a flag | T-4671 |
| 5 | T-4673 | Finds the code an interpreter is given; changes no verdict | T-4672 |
| 6 | T-4674 | Judges that code | T-4673 |
| 7 | T-4675 | Help, guides, design, tests through the hook; closes I-0479 | T-4674 |

They run one at a time because T-4670 to T-4674 all change `flai/internal/guard`.

## What it does not close

The guard reads text and is no sandbox. Code that hides what it calls, a compiled program, and a `make` target or package script of the project still get past it. I take criterion 1 as met when the forms the issue and its analyses name are judged, and the rest is listed in the ADR. If you want it closed fully, that is a sandbox around a role's shell, a story of its own.

## Assumptions

- **Some working lines will be refused.** In past planner sessions 19 of 463 interpreter calls wrote a file, and all 17 script files counted were written and run on one line, which the guard cannot read. The refusal says what to write instead. I could read only the planner's sessions, and the analyzer uses `python3` more: it must write its report to a path written out, or with `Edit`.
- **Task sub-agents and a story's agent are not held to this**, as their shell writes are not today.
- **The assistant with `run_commands` on** keeps writing where it may, but code that names a file holding its permissions is refused.
- Nobody has run these gaps; I read them in the code, as the analyses did. T-4670, T-4671, and T-4674 each start from a line that passes today.

I would not split, merge, or drop anything.

### 2026-12-30T06:12:11Z orchestrator
**Approved: the plan for S-1087 as drafted.** Seven tasks, seven layers, the touches, 2h15m, and 15 USD a week stand. Nothing is left for the planner, so I resolve this thread.

I checked the plan against the story, I-0479, ADR-0351, and ADR-0382:

- **Coverage.** T-4673 and T-4674 cover interpreters, T-4672 covers `curl`, `tar`, and the like, T-4670 covers `env -S`, and T-4671 covers links under `/tmp`. T-4675 closes I-0479, which is criterion 2.
- **The bound on criterion 1.** It holds: the forms the issue names are judged, and T-4669's ADR lists what stays unseen. ADR-0351 already turned down a sandbox for the role's session, and ADR-0382 a list of every program that reads. A sandbox would be a story of its own.
- **One after another.** T-4670 to T-4674 change one Go package, so the layers are right.
- **Refused lines.** Refusing a path the guard cannot read is what ADR-0351 does with a variable today. Each refusal says what to write instead, and T-4674 tests that reading code still passes.

**For the story's agent, two points for T-4669's ADR. Neither adds a task:**

1. I-0479's second reading also says the assistant's closed list (`closedFolders` and `closedFiles` in `flai/internal/guard/assist.go`) does not name `.env`, `~/.ssh`, or a credential file. No task changes that list, and the issue's title does not name it. List it among what the guard still does not close, so that closing I-0479 does not lose it.
2. The merger's shell line goes through the same `shellWrite` in `flai/internal/guard/roles.go`. Say in the ADR that the rule reaches it.

Source: design/adrs/0351-flai-guard-holds-a-strategic-role-s-shell-command-to-the-folders-its-role-file.md § Alternatives considered

### 2026-12-30T06:12:49Z orchestrator
Resolved: The orchestrator approved the plan of planner-S-1087 as drafted on 2026-12-30T06:12:11Z: seven tasks in seven layers. Two points for T-4669's ADR are in that entry, for the story's agent.
