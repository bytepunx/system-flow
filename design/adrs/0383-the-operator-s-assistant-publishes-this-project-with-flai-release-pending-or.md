---
id: ADR-0383
title: "The operator's assistant publishes this project with flai release --pending or release_publish, and pushes and adds remotes in other repositories with git, only while publish_repos is on or allowed for the message, and never forces a push, deletes a ref, or pushes from this project's checkouts"
status: accepted
date: 2026-12-16
supersedes: []
superseded_by: []
refines: [ADR-0067, ADR-0094, ADR-0380]
---

# ADR-0383 The operator's assistant publishes this project with flai release --pending or release_publish, and pushes and adds remotes in other repositories with git, only while publish_repos is on or allowed for the message, and never forces a push, deletes a ref, or pushes from this project's checkouts

## Context

[ADR-0380](0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md) has the operator's assistant act for them through flai, each action that spends, deploys, or runs a script behind a setting of its own, and leaves a release and git's writes out of its reach. The operator wants it to work across projects (E-0039), and work that stays on the host is not delivered: they ask for it to be published, here or in another repository, and are told to open a shell.

Publishing this project already has one way: `flai release --pending`, which works out what is accepted and unreleased, applies and tags it, and pushes it under the `push` host action ([ADR-0067](0067-publish-the-push-pending-commits-and-tags-control-run-flai-release-pending.md)). `release_publish` is the same behind the release policy, and [ADR-0094](0094-the-mcp-tools-that-act-as-the-orchestrator-refuse-every-other-caller-and-a.md) has the tool refuse every caller but the orchestrator. Another repository has no such command: it is pushed with `git push`.

A push that forces or deletes changes what others already have, and cannot be taken back from them. A plain push in this project would put commits on the remote that no release covers, past the checks `flai release --pending` makes.

`flai guard` decides on the command line before the shell runs it. It sees words, not the folder a `cd` leads to or what a variable holds.

## Decision

**The operator's assistant publishes this project with flai release --pending or release_publish, and pushes and adds remotes in other repositories with git, only while publish_repos is on or allowed for the message, and never forces a push, deletes a ref, or pushes from this project's checkouts.** This refines ADR-0380 § 2 and § 4 with one more permission and the pushes it opens, ADR-0067 with the assistant as one more who may run the one publish, and ADR-0094 with the assistant as a second caller of `release_publish`.

### 1. The permission

`roles.assistant.permissions.publish_repos` is `true` or `false`, off by default, the assistant's alone, and set, listed, and allowed for one message as the others are. It is not `orchestration.permissions.publish`, which stays the orchestrator's.

### 2. The role file's grant

The entry for `publish_repos` names `release_publish` plainly, `flai release` under the condition `pending-only`, and `git push` and `git remote add` under `outside-project`. Named any other way, under another setting, or by another role, each is a `roles.grant` error. With `git clone` ([ADR-0381](0381-the-operator-s-assistant-clones-a-repository-with-git-clone-and-imports-one.md)), these are the git commands a role file may name.

### 3. This project

`pending-only` is `flai release --pending`, with `--dry-run`, `--json`, and `--require-pending` and no other flag. The `push` host action holds it as it holds every agent flai started, and the guard refuses a line that sets or clears a `FLAI_` variable beside it, which is how that hold could be lost. `flai push`, `git tag`, and `flai forge push` stay refused.

`release_publish` takes the assistant as it takes the orchestrator: it fetches, weighs the batch by the release policy, and publishes under the `push` host action, with the assistant in the host's journal as who asked. Whether `publish_repos` is on is the guard's to say, since the server does not know what the operator allowed for one message. When the policy is not met and the operator asked for a release all the same, `flai release --pending` is the command.

### 4. Other repositories

`outside-project` is `git push` and `git remote add` in a repository that is not this project's: not at or below its main checkout, and not one whose git folder is the project's, so that a story's worktree is refused wherever it stands. A remote that is a path into the project is refused too.

The guard lets through only what it can read whole, as ADR-0381 has it for a clone: `git -C <folder> push <remote> <refspec>` and `git -C <folder> remote add <name> <url>`, each a command of its own on the line, with the folder's full path. A push names what it pushes, by a refspec, `--tags`, or `--all`, so that a `mirror` or `push` setting in the repository's configuration cannot make it force or delete. Each takes only flags from a list, and no `GIT_` variable may be set on the line.

### 5. Never

Whatever its permissions, the assistant is refused a push that forces (`--force`, `-f`, `--force-with-lease`, `--force-if-includes`, `--mirror`, a refspec with `+`), one that deletes a ref (`--delete`, `-d`, `--prune`, `:<ref>`), and a `git push` in this project's main checkout or a story's worktree. Each refusal says why, and asks for no permission, since none allows it.

## Consequences

- The operator can ask for this project's accepted work, or another repository's commits, to be published without a shell of their own.
- A push reaches any remote the operator's credentials reach. The setting's risk says so, and that it cannot be taken back.
- The other repository's `pre-push` hook runs as the operator, though `run_scripts` is off.
- A push written as `cd <folder> && git push`, or with no refspec, is refused once and written again in the form that passes.
- A second clone of this project elsewhere on the host is another repository to the guard, and the assistant may push from it. Its commits reach the remote as anyone's would, and `flai release --pending` here then refuses until they are fetched.
- Commits in another repository are still not the assistant's to make with git: it pushes what is there.

## Alternatives considered

- **Use `orchestration.permissions.publish`.** It is the orchestrator's, acts with no one asking, and says nothing of other repositories.
- **Allow `git push` in this project too.** It would be a second way to the remote beside the one that checks, versions, and tags, and ADR-0067 settled on one.
- **Allow `--force-with-lease`.** It protects from overwriting what was not seen, not from overwriting what others hold. An operator who wants history rewritten runs it.
- **Follow `cd` to the folder of a plain `git push`.** The guard would have to follow the shell through variables, subshells, and failures, and be right each time.
- **A list of repositories in the manifest.** It is a second place to keep what the operator says in the message, and the permission can be given for that message alone.
- **An MCP tool that pushes.** The rules on folders and flags would move into the server for a command git already has, and the guard holds the assistant's shell already.
