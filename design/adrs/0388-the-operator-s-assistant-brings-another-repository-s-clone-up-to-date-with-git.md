---
id: ADR-0388
title: "The operator's assistant brings another repository's clone up to date with git fetch, ls-remote, switch, checkout of a new or detached branch, and fast-forward merge and pull, only while commit_repos is on or allowed for the message, and never forces, prunes, discards local changes, resets a branch, or moves this project's checkouts"
status: accepted
date: 2026-12-17
supersedes: []
superseded_by: []
refines: [ADR-0383, ADR-0386]
---

# ADR-0388 The operator's assistant brings another repository's clone up to date with git fetch, ls-remote, switch, checkout of a new or detached branch, and fast-forward merge and pull, only while commit_repos is on or allowed for the message, and never forces, prunes, discards local changes, resets a branch, or moves this project's checkouts

## Context

[ADR-0386](0386-the-operator-s-assistant-commits-and-tags-with-git-in-repositories-outside-this.md) lets the operator's assistant stage, commit, and tag in another repository on the host under `commit_repos`, and [ADR-0383](0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md) lets it push there under `publish_repos`. Both take the clone as they find it. A fix belongs on the branch the package releases from, at its newest commit, and the host's clone is often behind its remote and on an old feature branch. [I-0499](../issues/I-0499-the-assistant-cannot-fetch-pull-or-check-out-a-branch-in-another-repository-so.md) records it twice: the guard refused `git fetch` and `git ls-remote`, and refuses every command that moves a clone to another branch or commit, so the operator had to fetch, check out, and fast-forward the clone in a shell before the assistant could go on.

Most ways of moving a clone keep what it holds. A fetch adds the remote's commits and moves the remote-tracking refs. A switch to a branch refuses when local changes would be lost. A fast-forward moves a branch only along its own history. Other forms of the same commands do not: a forced fetch or one that prunes drops refs, a switch or a checkout that forces or merges throws away or rewrites local changes, a branch created with `-B` or `-C` is reset, a merge that is not a fast-forward makes a commit nobody asked for, and a pull that rebases rewrites local commits. `git checkout <name>` checks out a file of that name when no branch has it, which throws away the file's changes, and the guard cannot tell the two apart from the words. `--upload-pack` and a remote git reads through a helper program run a program of the caller's choosing.

## Decision

**The operator's assistant brings another repository's clone up to date with git fetch, ls-remote, switch, checkout of a new or detached branch, and fast-forward merge and pull, only while commit_repos is on or allowed for the message, and never forces, prunes, discards local changes, resets a branch, or moves this project's checkouts.** This refines ADR-0386 § 2 with six more commands in the entry for `commit_repos`, and ADR-0383 § 2 and § 4 with six more git commands a role file may name under `outside-project` and the forms the guard reads.

### 1. The permission

The commands open under `roles.assistant.permissions.commit_repos`, which already opens `git add`, `git commit`, and `git tag` there. Bringing a clone up to date is the first step of committing a fix in it, and an operator who lets the assistant commit in a repository lets it move that repository to the commit the fix belongs on. No new permission is added. `publish_repos` still alone opens a push.

### 2. The role file's grant

The entry for `commit_repos` names `git fetch`, `git ls-remote`, `git switch`, `git checkout`, `git merge`, and `git pull`, each under `outside-project`, beside `git add`, `git commit`, and `git tag`. They join the git commands a role file may name (`roles.GitGrants`). Named plainly, under another setting, or by another role, each is a `roles.grant` error, as the others are.

### 3. The forms the guard reads

Each passes only as a command of its own on the line, as `git -C <folder> <command>`, with the folder's full path and not this project's, no `GIT_` variable or `HOME` set on the line, no command substitution, and no flag but those listed:

| Command | Form | Flags |
|---------|------|-------|
| fetch | `git -C <folder> fetch <remote> [<refspec>...]`, or `fetch --all` with no remote | `--all`, `--tags`, `--no-tags`, `--dry-run`, `--quiet`, `--verbose`, `--progress` |
| ls-remote | `git -C <folder> ls-remote <remote> [<pattern>...]` | `--branches`, `--heads`, `--tags`, `--refs`, `--symref`, `--quiet` |
| switch | `git -C <folder> switch <branch>`, `switch --detach <commit>`, or `switch -c <new> [<start>]` | `--create`, `-c`, `--detach`, `--track`, `--no-track`, `--guess`, `--no-guess`, `--quiet`, `--progress` |
| checkout | `git -C <folder> checkout -b <new> [<start>]`, or `checkout --detach <commit>` | `-b`, `--detach`, `--track`, `--no-track`, `--quiet`, `--progress` |
| merge | `git -C <folder> merge --ff-only <commit>` | `--ff-only`, which it must give, `--quiet`, `--verbose`, `--progress`, `--stat`, `--no-stat` |
| pull | `git -C <folder> pull --ff-only [<remote> [<branch>]]` | `--ff-only`, which it must give, `--tags`, `--no-tags`, `--quiet`, `--verbose`, `--progress` |

A remote is a name, a URL, or a path, and not one git reaches through a helper program, as for a push. A refspec names no destination and no `+`, so a fetch moves only the remote-tracking refs and `FETCH_HEAD`. A merge names one commit. A plain `git checkout <name>` is refused, naming `git -C <folder> switch <name>`, which never reads a name as a path.

### 4. Never

Whatever its permissions, the assistant is refused, with the reason and no permission to ask for:

- each of the six in this project's main checkout or a story's worktree, whose branches flai moves, with `flai stream sync` and an acceptance;
- a fetch or a pull that forces (`--force`, `-f`, a refspec with `+`) or prunes (`--prune`, `-p`, `--prune-tags`, `-P`), and any of them with `--upload-pack` or `--exec`;
- a switch or a checkout that throws away or merges local changes (`--force`, `-f`, `--discard-changes`, `--merge`, `-m`), resets a branch (`-B`, `-C`, `--force-create`), makes an orphan branch, or checks out paths (`--`, a pathspec, `--patch`, `--ours`, `--theirs`);
- a merge or a pull that is not a fast-forward (`--no-ff`, `--ff`, `--squash`, `--rebase`, `-r`, a strategy), or that aborts, quits, or continues a merge.

Each is read in the abbreviations and clusters of flags git takes.

### 5. How it uses them

Its role file has it fetch the remote, look at where the clone stands with `git -C <folder> status` and `log`, and switch to the branch the operator named, or the one the package releases from, before it changes a file. It fast-forwards that branch to its remote with `merge --ff-only` or `pull --ff-only`. When the clone has local changes or commits that are not on the remote, it says what it found and leaves them to the operator, rather than moving the clone past them.

## Consequences

- The operator can ask for a fix in a package whose clone is behind, and have the assistant bring the clone up to date, commit, push, and publish, each step behind a permission they gave.
- A switch or a checkout runs the repository's `post-checkout` hook, and a merge or a pull its `post-merge` hook, as the operator, though `run_scripts` is off, as a commit runs its hooks under ADR-0386. The setting's risks say so.
- A fetch reaches any remote the operator's credentials reach, and a pull reaches the one its branch tracks.
- A repository's configuration may still prune on fetch (`fetch.prune`). It drops remote-tracking refs only, never a branch or a commit of the clone's own.
- A checkout written the bare way, or a merge without `--ff-only`, is refused once and written again in the form that passes.
- A second clone of this project elsewhere on the host is another repository to the guard, as it is for a push and a commit.

## Alternatives considered

- **A permission of its own, such as `update_repos`.** It would be one more setting for a step that is only ever taken to commit there, and a manifest key, a settings row, and a dashboard toggle to keep beside `commit_repos`.
- **Under `publish_repos`.** A push and a fetch both reach the remote, but a push publishes and a fetch does not; an operator who lets the assistant commit and not push could not then bring the clone up to date.
- **Allow `git checkout <name>`.** The guard would have to ask git whether a branch of that name exists before it decides, and a name that is both a branch and a file is still read by git's rules, not the guard's.
- **Allow `git reset --hard` to the remote.** It throws away local changes and commits; the operator who wants that runs it.
- **Allow `git fetch` and `ls-remote` with no permission, since they change no file of the clone's.** They reach the network with the operator's credentials, and are taken only on the way to a commit.
