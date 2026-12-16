---
id: ADR-0381
title: "The operator's assistant clones a repository with git clone and imports one with flai import only while import_projects is on or allowed for the message, and only below one of the host's import folders, which flai names to the guard in the turn's environment"
status: accepted
date: 2026-12-16
supersedes: []
superseded_by: []
refines: [ADR-0035, ADR-0380]
---

# ADR-0381 The operator's assistant clones a repository with git clone and imports one with flai import only while import_projects is on or allowed for the message, and only below one of the host's import folders, which flai names to the guard in the turn's environment

## Context

[ADR-0380](0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md) has the operator's assistant act for them through flai, each action that spends, deploys, or runs a script behind a setting of its own, and leaves git's writes and everything outside the project out of its reach. The operator wants it to work across projects (E-0039). The first step of that is bringing a repository under flai, and it takes two commands the assistant is refused: `git clone`, for a repository that is not on the host yet, and `flai import`.

Both write outside the project. [ADR-0035](0035-repositories-under-folders-the-operator-names-can-be-imported-from-the-board.md) already says where a repository may be imported from without the operator at a shell: below a folder they named with `flai serve import add`, kept in the host's `import_roots`. Naming the folder is their consent, and `flai serve` serves what is imported there. The host configuration is the operator's alone ([ADR-0220](0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md)).

`flai guard` decides on the command line before the shell runs it. It sees words, not what the shell makes of them, and it runs in a hook whose environment is the turn's. That environment has no `FLAI_CONFIG`, so a guard that looked for the host configuration could read another file than the one `flai serve` runs on.

## Decision

**The operator's assistant clones a repository with git clone and imports one with flai import only while import_projects is on or allowed for the message, and only below one of the host's import folders, which flai names to the guard in the turn's environment.** This refines ADR-0380 § 2 with a tenth permission, its § 4 with the one git write a permission opens, and ADR-0035 with a second way to use the folders it names.

### 1. The permission

`roles.assistant.permissions.import_projects` is `true` or `false`, off by default, the assistant's alone, and set, listed, and allowed for one message as the others are. It opens `git clone` and `flai import`, and nothing else of either program: `git commit`, `git init`, and `flai import test` stay refused, and so does `flai serve import add`.

### 2. The role file's grant

A role file names both calls under the condition `under-import-root`, in the entry for `import_projects`. `git clone` is the one git command a role file may name. Named plainly, under another setting, or by another role, either is a `roles.grant` error, and `flai import *` is one too.

### 3. The folder

The folder a repository is cloned into, or imported from, must be below an import folder, and not be one itself. `..` and symbolic links are followed to where they lead. A path must pass both as the file system follows it and as `filepath.Clean` shortens it, since git does the first and flai the second. A refusal names the import folders and says that only the operator adds one, with `flai serve import add`.

Whatever starts a turn reads `import_roots` from the configuration it runs on and puts the folders in `FLAI_IMPORT_ROOTS`, beside `FLAI_ALLOW`. The guard reads it in its hook's own environment, for the role `assist` alone. A folder added while a turn runs counts from the next message.

### 4. The forms that pass

The guard lets through only what it can read whole: `git clone <repository> <folder>` as a command of its own, and `flai import <folder>`. The folder is given by its full path. Each takes only flags from a list. Those left out name a program (`--upload-pack`, `-c`), a template, a configuration file, a layout, or a second folder, or have flai import a project again (`--force`). A word holding a `$`, a backtick, a `{`, or a backslash is refused, and so is a repository read through a helper program, such as `ext::<command>`. Each refusal says the form to write.

`flai import`'s `--commit` and `--formula` are on the list. They commit the import in the repository imported, as the board's import does, and run that repository's tests, which the setting's risk says.

## Consequences

- The operator can ask for a repository by its URL or its path and have it imported and served with no shell of their own, once they have named a folder for it.
- With no import folder on the host, the permission opens nothing, and the refusal says what to run.
- A clone the operator would write with `~`, a relative path, or no folder at all is refused once and written again in the form that passes.
- An imported repository's tests run as the operator when the import commits, though `run_scripts` is off.
- The guard reads command lines. What another program the assistant runs does to a folder between the check and the clone, it does not see, as with every rule of [ADR-0361](0361-flai-guard-judges-a-script-file-a-shell-is-given-by-what-it-runs-and-a-role-s.md).

## Alternatives considered

- **Let it clone and import anywhere while the setting is on.** A setting turned on for one project's assistant would reach every folder the operator can write. The folders are consent already given, in the place it is kept.
- **A list of folders in the project's manifest.** Folders are the host's, differ between hosts, and would be a second list beside `import_roots`.
- **Have the guard read the host configuration.** It cannot tell which file `flai serve` runs on, and in a project that runs flai with a configuration of its own, as this one does, it would read the wrong one.
- **Work out where a relative path or a missing folder would land.** The guard would have to follow `cd`, `~`, and variables as the shell does, and be right each time. Asking for the full path costs the assistant one more try.
- **An MCP tool that clones and imports.** flai would run the clone on behalf of whoever calls the server, and the rule on folders would move into the server. The two commands exist, and the guard already holds the assistant's shell.
