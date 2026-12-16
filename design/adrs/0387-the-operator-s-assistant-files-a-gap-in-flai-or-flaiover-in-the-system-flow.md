---
id: ADR-0387
title: "The operator's assistant files a gap in flai or flaiover in the system-flow project served on the host with flai issue --upstream, and writes through flai in no other project but its own"
status: proposed
date: 2026-12-16
supersedes: []
superseded_by: []
refines: [ADR-0014, ADR-0380, ADR-0385]
---

# ADR-0387 The operator's assistant files a gap in flai or flaiover in the system-flow project served on the host with flai issue --upstream, and writes through flai in no other project but its own

## Context

[ADR-0385](0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md) makes each trip to the shell friction to record: when the operator has to use one for something flaiover could do, or an agent has to send them to one, it is an issue under `design/issues/`. The gap is then nearly always in flai or flaiover, whose project is system-flow. The operator's assistant meets it wherever the operator works, which is mostly another project.

[ADR-0014](0014-design-issues.md) gives each project its own `design/issues/`, and the assistant could file only there ([ADR-0380](0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md) § 1). A gap filed in the project where it was met is out of sight of the project that can close it. So such gaps were told to the operator, and forgotten.

Three things were open: how the assistant reaches system-flow's issues, how flai knows which project on the host is system-flow, and what becomes of an issue written there by a turn in another project.

## Decision

**The operator's assistant files each gap in flai or flaiover that has it send the operator to a shell as an issue in the system-flow project served on the host, with `flai issue new` and `bump --upstream`, and writes through flai in no other project but its own.** This refines ADR-0014 for an issue that comes from another project, ADR-0380 § 1 and § 4 for one write outside the assistant's project and the refusal of the rest, and ADR-0385 § 2 for where the assistant records such friction.

1. **What it files.** A step it has to tell the operator to do by hand that flai or flaiover could do, in the same turn, naming the issue in its answer by ID and project. It files nothing for a permission that is only off, for a step a document gives a reason to keep in a shell (ADR-0385 § 5), or for a gap that is the other project's own to fix. It looks for an open issue of the same gap first, and bumps that one.
2. **The command.** `flai issue new`, `bump`, and `list` take `--upstream`, which has them act on the system-flow project from any project's checkout. `new --upstream` bumps the open issue of the same title rather than open a second. It is no permission of the assistant's: its role file grants `flai issue new` and `bump` already.
3. **Which project.** The served project whose `system-flow.yaml` has `github.com/bytepunx/system-flow` as its `repo`, in any form of that address: a registered one, or one below an import folder. The checkout the command runs in is taken when it is system-flow's own. With none, the command fails, writes nothing, and falls back to no other project. The assistant then gives the issue's text in its answer, and says the gap was not recorded.
4. **What the issue says.** flai writes `Project: <name>.` in each instance, the project the command ran in, so the assistant cannot leave it out, and names no story, since the one at work is the other project's. `--note` is required. The role file says what goes in it, and that no secret, no customer data, and nothing copied from the other project's files does. flai refuses text with the shape of a secret.
5. **Uncommitted.** The issue and `summary.md` stay uncommitted in system-flow's main checkout. The next acceptance there commits them ([ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)), and so does the start of a story made from an issue that is uncommitted ([ADR-0352](0352-flai-story-start-and-flai-stream-open-commit-the-main-checkout-s-uncommitted.md)). `--upstream` refuses `--commit` and `--autocommit`.
6. **What stays closed.** `flai guard` refuses the assistant every flai write its role file grants when the line changes to a folder outside its project, with `cd`, `pushd`, `env -C`, `sudo -D`, or `find -execdir`, or when its session stands in one. The refusal names `--upstream`. `flai import`, which names its folder and is held to the import folders, is judged as before. The assistant's project is the one its turn was started in, as Claude Code names it to the hook in `CLAUDE_PROJECT_DIR`, so another project's manifest and role file open nothing to it.

## Consequences

- The gaps the operator meets in every project are counted in one place, and the one who can close them sees which projects they come from.
- A host that does not serve system-flow records nothing. That is most hosts but the ones system-flow is made on, and the operator there has the text to pass on.
- A fork of system-flow under another `repo` is not found.
- The name of a project is written in system-flow's repository, which others may read. The operator who wants a name kept out of it has to say so to the assistant, or edit the issue before it is committed.
- An issue waits uncommitted until the next acceptance in system-flow, as one filed with `issue_new` there does.
- Whether a gap is the same as an open issue's, and whether the note holds another project's data, is the assistant's judgement. The guard reads the call, and the secret check knows shapes alone.
- The guard counts every folder a line changes to for the whole line, so it refuses some lines that end in the project, such as `cd a/b && cd .. && flai touches …`. It reads words and is no sandbox: a program that changes folder by itself, such as `make -C`, is not seen.

## Alternatives considered

- **The MCP tool `issue_new` with its `project` argument.** A turn's HTTP MCP server serves the one project it was started for. Serving it a second would open every other tool there too, and the guard would have to judge each by its argument.
- **The host API's `issue.new`, through `flai hostapi`.** It answers for the project in the working directory, and commits there. The guard refuses it to the assistant, whose role file lists no such call, and granting it would grant a channel with every other method on it.
- **`cd` into system-flow and `flai issue new` there.** It is what the guard let through before, along with every other flai write in any project on the host.
- **A host setting that names the system-flow project.** One more thing to set on each host, and wrong once the folder moves. The manifest says it already.
- **The project named `system-flow`.** Any project may take the name.
- **A commit of the issue as it is filed.** It would be a git write in another repository from a turn that was not asked for one, beside whatever system-flow's agents are doing in that checkout.
- **An issue on GitHub.** It would publish text from another project with no one looking at it first, and system-flow plans from `design/issues/`.
