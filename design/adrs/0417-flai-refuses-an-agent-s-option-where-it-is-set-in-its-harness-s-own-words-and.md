---
id: ADR-0417
title: "flai refuses an agent's option where it is set, in its harness's own words, and flai serve keeps one thread open while a strategic agent cannot be started or an open story holds a refused option"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0037, ADR-0372]
topics: [agents, harness, settings, threads, cli]
---

# ADR-0417 flai refuses an agent's option where it is set, in its harness's own words, and flai serve keeps one thread open while a strategic agent cannot be started or an open story holds a refused option

## Context

On 2026-12-24 the operator set the project's default agent from the dashboard with `roles.explore.config.effort=medium`. flai took it and committed it. The `claude-code` adapter takes a model for a sub-agent role and no options, so it refused every start that carried the block. I-0586 records what followed: 678 failed starts over four days, no thread to the operator, and S-1068, made on schedule meanwhile, still failing after the default was put right.

Three things let it happen.

- **Nothing judges an option before a start.** The manifest checks a block's shape alone, since what a harness's name resolves to is the host's (ADR-0372 § 1). The adapter alone knows which options it takes, and it says so only while it builds a start.
- **A failed start reaches nobody.** It is on the run and in the journal. [ADR-0332](0332-a-run-that-ends-on-the-harness-s-failed-login-holds-every-start-on-its-account.md) opens a thread for a failed login, and nothing does for a start that never ran.
- **A story copies the default agent when it is made** ([ADR-0037](0037-a-story-copies-the-project-s-default-agent-when-it-is-made.md)). Putting the default right leaves the copy as it was.

## Decision

**A write that sets an agent block refuses each option the block's harness refuses, in the words its start uses. A story that only copies the default agent is made and warned of. `flai check` lists what is refused already, and `flai serve` keeps one thread open to the operator while a strategic agent cannot be started or an open story's own block holds a refused option.** This refines ADR-0372 § 1 and ADR-0037. The rest of each stands.

### 1. The harness says what it refuses

Each adapter answers which options of an agent block it refuses, without building a start: an option of the agent's own `config`, a sub-agent role it does not have, a role on a harness of another type, and an option of a role. Its start refuses with the same function, so a save and a start cannot differ. `container` answers for its inner harness. `command` refuses nothing, because the operator's program reads the options.

Each answer begins with the key it is about, such as `agent role explore config effort`, and ends with the start's words. The code is `flai/internal/harness/refused.go`. It is given how a name resolves and reads no host configuration itself.

### 2. Refused where it is set

`flai agent set`, `flai edit`, `flai story new`, `flai manifest set`, and the MCP tools `item_new` and `item_edit` resolve the harness on the host as a start does (ADR-0372 § 2), with ADR-0261's fallbacks for a block that names none. They refuse the write when the block, as it would be after it, holds an option the harness refuses. Nothing is written. The dashboard's saves run those commands, so they refuse too. The refusal says how to remove the option.

- **A block refused already, changed in another field**, is refused until the option goes. The same write may remove it, and a write that only removes it is taken. An agent that cannot start is not worth a commit of its model.
- **A write judges only the options its own block holds.** An option that comes from the default agent under it is the default's to put right, and holds up no write of another block. A write that sets no agent field is not judged. Nor does a new harness for the default agent judge the blocks that fall back to it: an option of theirs that the new harness refuses is `flai check`'s to list, and the thread's once a start fails.
- **A write that only turns an agent or a role off is taken**, so that an agent that cannot start can always be turned off. Turning it on is judged.
- **The default agent is judged whether it is on or off, and so is a role it turns off.** ADR-0372 § 4 turns off the stories' agents with the one, and a sub-agent of their sessions with the other. Every strategic agent still falls back to the block, and its start gives its harness the option. Any other block turned off is not judged, since nothing starts with it.
- **A harness whose name does not resolve** is not judged: the write is taken as today, `flai check` warns `agent.harness`, and the start refuses.
- **A host configuration that cannot be read** is not judged either, nor is `none`, which flai starts nothing on. A repository is edited on hosts that run no agent.

### 3. A copied default is no refusal

A story made with the project's default agent, and no agent field of its own, is made even when that default holds a refused option. A story made on a schedule must not be lost to a setting nobody gave it. The command that made it (`flai story new`, `flai issue story`, or `flai formula run`) warns on its error stream, the MCP tool (`item_new` or `issue_story`) in its answer, and the story is listed as § 4 and § 5 say.

### 4. `flai check` lists what is refused already

One rule in `flai/internal/check/hostchecks.go` reports each refused option of the manifest's agent blocks, on `system-flow.yaml` with its key, and of each open story's own block, on the story's file with the command that removes it. It is a warning `--strict` passes over, marked as unchecked where the host cannot be read, for the reason ADR-0372 § 1 gives: another host, or CI, resolves the name otherwise. A story that is done, cancelled, or archived is history and is left alone.

flai lists the stories and rewrites none. A story's agent block is the operator's. They remove the option, or a role its harness cannot run, in the story's editor, which gains a control for each, or with `flai edit`.

### 5. One thread

`flai serve` keeps one thread by `flai serve` open on `system-flow.yaml` while there is something to name, as ADR-0332 § 4 does for a failed login (`flai/internal/serve/refused_thread.go`):

- **a strategic agent whose newest run could not be started**, whatever the cause, with the reason its start gave. The planner, the orchestrator, the analyzer, the curator, and each role the project defines count once each, over all their items;
- **an open story whose own block holds a refused option**, by § 4's list.

A start held for the budget, an image job, or the MCP server has not failed, and is not named. Nor is an agent the operator turned off, nor a start refused before a run is recorded, as every strategic agent's but the orchestrator's is on a harness that is disabled or not listed (ADR-0372 § 3): the list is read from the runs. The thread sends the operator to the Agents page or to the story's editor.

It is recorded in the serve folder by project, so it is opened once and a restart of `flai serve` opens no second. A new entry is written only when what it names changes. A start refused for an option leaves the list once the harness would refuse the block no more. Any other failed start leaves it once that role has a later run that started. When nothing is left, `flai serve` resolves the thread with an entry saying so.

**The operator may resolve it while an agent still cannot start.** `flai serve` then opens no other while the same list stands: they have read it. When the list gains or changes a name, it opens a new thread.

## Consequences

- Each part of I-0586 has its answer: the save of 2026-12-24 is refused where it was made (§ 1, § 2), the first failed start opens a thread the operator reads from wherever they are (§ 5), and S-1068 is named by the thread and by `flai check` until its option is removed (§ 4).
- A harness that takes a new option changes one list, and its saves, its check, and its starts change together.
- A save can still be taken and a start refused, where the host that saved could not judge. The check and the thread are for that.
- An option for a sub-agent role stays refused on `claude-code`. The operator who wants the explorer at another effort has a model to choose, and no more.
- `design/system/flai-cli.md`, `strategic-agents.md`, `project-manifest.md`, and the user and operator guides describe the refusal, the check, and the thread.

## Alternatives considered

- **Check only at the start, as today.** It costs nothing, and it is what cost four days: whoever sets the option is gone by the time it is refused.
- **Judge options in `flai/internal/manifest`.** Every write passes there already. But the manifest does not know what a harness's name resolves to, and ADR-0372 took that knowledge out of it because it is the host's.
- **flai rewrites the stories that copied a refused option.** It saves the operator a step. It also changes a setting that is theirs, in a file that may be in a story's worktree at that moment, and cannot tell an option copied from one given.
- **One thread for each role, or each failed run.** One cause stops every role at once, as it did here, and would open a thread for each. The operator needs the list, once.
- **Pass a role's options to Claude Code instead of refusing them.** It would make this one setting work. The next option an adapter does not take would fail the same way, so it is a feature of its own, not this remedy.
- **Refuse to make a story whose copied default is refused.** The scheduled story would fail to be made, where nobody is there to read the refusal.
