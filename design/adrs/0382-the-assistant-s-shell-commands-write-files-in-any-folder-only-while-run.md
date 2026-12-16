---
id: ADR-0382
title: "The assistant's shell commands write files in any folder only while run_commands is on or allowed for the message, never the files that hold its permissions, and run_scripts governs every interpreter's script files"
status: accepted
date: 2026-12-16
supersedes: []
superseded_by: []
refines: [ADR-0351, ADR-0380]
---

# ADR-0382 The assistant's shell commands write files in any folder only while run_commands is on or allowed for the message, never the files that hold its permissions, and run_scripts governs every interpreter's script files

## Context

[ADR-0380](0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md) has the operator's assistant act for the operator through flai, with nine permissions for what spends, deploys, or runs a script. It is held to [ADR-0351](0351-flai-guard-holds-a-strategic-role-s-shell-command-to-the-folders-its-role-file.md) too: a shell command that writes a file outside the temporary folder is refused, since its role file names no folder. So it cannot make a folder, copy a file, or keep a build's output, in this checkout or in another folder on the host, and no setting changes that. E-0039 asks that the operator be able to let it.

ADR-0380 also counts as a script file only what a shell runs. `python3 build.py` passed with `run_scripts` off, though it does as much as `bash build.sh`.

An assistant that can write any file could turn on its own permissions in `system-flow.yaml`, change the host configuration that [ADR-0220](0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md) keeps from every agent, remove the hook that runs the guard, or write a git hook. A permission to run commands must not carry those with it.

## Decision

**The assistant's shell commands write files in any folder only while run_commands is on or allowed for the message, never the files that hold its permissions, and run_scripts governs every interpreter's script files.** This refines ADR-0380 § 2 with a tenth permission and a wider script file, and ADR-0351 for one role whose writes a permission opens.

### 1. run_commands

`roles.assistant.permissions.run_commands` is `true` or `false`, off by default, and the assistant's alone. The operator sets it as the others, or allows it for one message.

It governs what ADR-0351 counts as a write: a redirection to a file, `cp`, `mv`, `rm`, `mkdir`, `sed -i`, and the rest. Off, such a write outside the temporary folder is refused, and the refusal names the setting. On or allowed, it passes in any folder on the host. A role file grants it with `writes: true` in the entry under `run_commands`, since no list of tools or commands names it. `writes: true` under another permission is a `roles.grant` error.

A program whose writes the guard does not see, such as `npm install` or `make`, passes with the permission off, as before.

### 2. What it does not open

A shell command that writes one of these stays refused, wherever it lies outside the temporary folder:

- a path in a `.git`, `.claude`, or `.flai` folder, or in `workflows/roles`;
- `system-flow.yaml`, `.mcp.json`, `.claude.json`, or `.gitconfig`.

They hold the assistant's permissions, the host's and the harness's settings, and git's records. While the permission is on, `cd` into one of the folders is refused too, since a later write there names neither. Copying or moving a file of one of these names is refused by that name.

Git's writes, a flai command the role file does not grant, the flai commands that write the host's configuration, and the file tools, `Edit` and `Write`, stay refused as before.

### 3. Script files

`run_scripts` governs a script file whatever runs it: a shell, or another interpreter the guard knows, such as `python3`, `node`, `perl`, or `ruby`. The file is the interpreter's operand, the value of its flag for one, such as `awk -f`, or what `<` or `cat` feeds it. A program named by a path is a script when its first line is `#!`, whatever that names. Code the line itself gives, as `python3 -c` does, and a module, as `python3 -m` runs, are no script file.

The guard reads a shell script for its flai and git commands. It does not read another interpreter's.

## Consequences

- The operator asks for a folder, a copy, or a build's log in a conversation, and it is done, after one question at most.
- With the permission on, the assistant can overwrite or delete any file the operator can, and no commit keeps what was there. Its instructions have it name what goes, and ask, before it removes something the operator did not name. That is an instruction, not a check.
- The guard reads a command's words and is no sandbox. A symbolic link, a variable that holds a closed path, the removal of a folder above one, and a program's own writes are not seen. A host configuration that `FLAI_CONFIG` puts outside `.flai` is not told from another file.
- A copy of `system-flow.yaml`, to any name outside the temporary folder, is refused with the permission on.
- With `run_scripts` off, a tool run by a path such as `node_modules/.bin/vitest` is refused where it passed. Run by name, as `npx vitest`, it passes.
- A project whose role file predates this grants no write until `flai upgrade`, and `flai check` warns of a setting that is on and allows nothing.

## Alternatives considered

- **Ask for the permission before every command that is not a read.** It would cover `npm install` and `make`. The guard would need a list of every program that reads, and the assistant runs those commands today.
- **Open the project's checkout alone.** It is narrower. The epic asks for work in other folders, and the guard would still need the closed files.
- **Open every file.** The assistant could then give itself each of the other permissions with one `sed -i`.
- **Name the folders in the role file's `files`.** It opens `Edit` and `Write` too, holds no path outside the project, and cannot be allowed for one message.
- **Leave other interpreters' scripts as they were.** `run_scripts` would then stop `bash x.sh` and not `python3 x.py`, which the operator who leaves it off does not expect.
