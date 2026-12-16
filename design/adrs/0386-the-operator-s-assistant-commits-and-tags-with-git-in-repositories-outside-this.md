---
id: ADR-0386
title: "The operator's assistant commits and tags with git in repositories outside this project only while commit_repos is on or allowed for the message, and publishes an npm package from a folder outside it only while publish_packages is, and never amends, skips a hook, moves or deletes a tag, takes back a version, or changes the npm account"
status: accepted
date: 2026-12-16
supersedes: []
superseded_by: []
refines: [ADR-0380, ADR-0383]
---

# ADR-0386 The operator's assistant commits and tags with git in repositories outside this project only while commit_repos is on or allowed for the message, and publishes an npm package from a folder outside it only while publish_packages is, and never amends, skips a hook, moves or deletes a tag, takes back a version, or changes the npm account

## Context

[ADR-0383](0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md) lets the operator's assistant push another repository, and leaves the commits in it to somebody else: it pushes what is there. A story here may wait on a fix to a package the operator maintains elsewhere on the host. With `run_commands` ([ADR-0382](0382-the-assistant-s-shell-commands-write-files-in-any-folder-only-while-run.md)) the assistant can change that package's files, and then has to send the operator to a shell to commit, tag, and publish it.

A commit and a tag stay on the host until a push, and most can be undone there. A published version cannot: npm never lets a version's number be used again, and takes one back only within limits. It also goes out under the operator's npm login, to whoever installs the package. The two risks are far apart, and an operator may want the first and not the second.

A commit that amends, and a tag that moves, change what others may hold already. A commit that skips the hooks goes past the checks the repository's owner put there. `npm version` writes the version, commits it, and tags it in one step, in whatever repository it runs.

`npm publish` with no folder publishes the working directory. `npm --prefix <folder> publish` does too, since npm reads the folder to publish from its operand alone. The assistant's working directory is this project.

## Decision

**The operator's assistant commits and tags with git in repositories outside this project only while commit_repos is on or allowed for the message, and publishes an npm package from a folder outside it only while publish_packages is, and never amends, skips a hook, moves or deletes a tag, takes back a version, or changes the npm account.** This refines ADR-0380 § 2 and § 4 with two more permissions and what they open, and ADR-0383 § 2 and § 4 with three more git commands a role file may name and more calls under `outside-project`.

### 1. The permissions

`roles.assistant.permissions.commit_repos` and `roles.assistant.permissions.publish_packages` are each `true` or `false`, off by default, the assistant's alone, and set, listed, and allowed for one message as the others are. Neither gives the other, and neither gives a push, which stays `publish_repos`'s.

### 2. The role file's grant

The entry for `commit_repos` names `git add`, `git commit`, and `git tag`, and the one for `publish_packages` names `npm publish`, `pnpm publish`, and `yarn publish`, each under `outside-project`. That condition now stands under three permissions, and each call is held to its own: `git push` named in the entry for `commit_repos` is a `roles.grant` error, as is each of these named plainly, under another setting, or by another role. A role file names no other command of a package manager.

### 3. Commits and tags

The guard lets through `git -C <folder> add <path>`, `git -C <folder> commit -m <message>`, and `git -C <folder> tag <name>`, read whole as ADR-0383 § 4 has it for a push: a command of its own, the folder by its full path and not this project's, flags from a list, and no variable on the line that sets git's repository or tells a hook manager to skip. A commit gives its message, since an editor would hold the turn. The message stands in quotes and holds no `$`, backtick, or backslash.

### 4. A package

The guard lets through `npm publish <folder>`, `pnpm publish <folder>`, and `yarn publish <folder>`, a command of its own, with the package's folder as its one operand, by its full path. The folder is not this project's, a worktree's, or one that holds them. An archive, a URL, and a git address are refused, since the guard cannot see what they hold, and so are a publish with no folder and one with `--prefix`. Its flags come from a list, which leaves out another registry, a one-time password, skipped scripts, and every flag by which yarn changes the version. `--dry-run` needs the permission too, as it runs the package's scripts.

### 5. Never

Whatever its permissions, the assistant is refused, with the reason and no permission to ask for:

- `git add`, `git commit`, `git tag`, and a publish in this project's main checkout or a story's worktree;
- `git commit --amend`, and a commit that skips the hooks with `--no-verify`, `-n`, or `core.hooksPath`;
- `git tag -f` and `git tag -d`;
- `unpublish`, `deprecate`, `undeprecate`, `dist-tag`, `owner`, `access`, `team`, `org`, `trust`, `profile`, `token`, `login`, `logout`, `adduser`, and `stage`, through any of the three managers, and the login keys of their configuration;
- `npm version`, `pnpm version`, and `yarn version`. The refusal names the way instead: change the version in `package.json` from the shell under `run_commands`, then commit and tag it under `commit_repos`.

Each is read in the abbreviations, aliases, and clusters of flags git and npm take.

### 6. How it releases a fix

Its role file has it run the repository's own tests, change the version, look at what `npm publish <folder> --dry-run` would send, and only then commit, tag, push, and publish, since a tag is never moved. It publishes only the package and version the operator asked for. It reports a publish npm refuses, for a login or a one-time password, as failed, and never logs in or asks for a code.

## Consequences

- The operator can ask for a fix to a package a story waits on and have it committed, tagged, pushed, and published without a shell of their own, each step behind a permission they gave.
- A commit runs the other repository's hooks, and a publish the package's own scripts, as the operator, though `run_scripts` is off. The settings' risks say so.
- A publish goes to the registry the operator's npm configuration and the package's `publishConfig` name, and passes only where their login needs no one-time password. The guard reads neither.
- The guard reads `npm`, `pnpm`, and `yarn` by name. A package's own release script, run with `npm run`, and another tool that publishes, such as `bun publish` or `lerna publish`, are not read, as `npm run` was not before. The assistant's instructions forbid going around a refusal that way.
- The guard reads these three programs only for the assistant and its sub-agents. Every other session is held as before: git's writes as its rules have them, and no rule on npm.
- A message with a `$` or a backtick, or a commit written as `cd <folder> && git commit`, is refused once and written again in the form that passes.
- A second clone of this project elsewhere on the host is another repository to the guard, as it is for a push.

## Alternatives considered

- **One permission for commits, pushes, and packages.** An operator who lets the assistant commit a fix would also let it publish a version that can never be taken back.
- **Allow `npm version`.** It would have to be held to the folder, to its flags, and to the commit and tag rules, through npm's own configuration, for what an edit and two git commands do. The operator decided against it.
- **Allow `npm --prefix <folder> publish`.** It publishes the working directory, this project, whatever the prefix says.
- **Let `npm publish --dry-run` through without the permission.** It sends nothing, but runs the package's scripts as a publish does.
- **Allow an amend of a commit not yet pushed.** The guard cannot tell what others fetched, and a second commit does the same work.
- **Refuse the commands to every session.** A story's agent may have to publish what its story is about, and no story has asked for that rule.
