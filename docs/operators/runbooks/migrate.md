---
title: "Runbook: migrate"
updated: 2026-12-30
status: active
---

# Migrate

Moving flai and the dashboard to another machine, moving a project on one, bringing a project to a newer template or ID format, carrying host settings into each project's manifest, and crossing a release that changed how things are kept.

## To another machine

The host's registry (`serve/projects.json`, `removed.json`, `dashboards.json`) and the host actions in the configuration name projects by absolute path and the credential by its file's path, so they are not carried over: on the new machine each project is registered again, which also rewrites them.

### flai

1. On the old machine, stop agents being started, let running ones finish their stories, and back up ([backup.md](backup.md)): the configuration, the two dashboard secrets, the journal if you want the record, and each project's bundle and uncommitted files.

   ```bash
   flai serve disable agent --all-projects
   flai host stop
   umask 077
   tar -C ~/.flai -czf ~/flai-move.tar.gz config.json serve/dashboard.token serve/dashboard.agent-key serve/journal.jsonl
   ```

2. On the new machine, install flai ([install.md](install.md#flai)), then put back the configuration and secrets:

   ```bash
   tar -C ~/.flai -xzf ~/flai-move.tar.gz
   flai serve actions         # the host actions and the paths they are on, from the old machine
   ```

3. Turn every host action off, so that none is on for a path that now means something else, then check what else names the old machine:

   ```bash
   for action in push agent checks dashboard host settings; do flai serve disable "$action" --all-projects; done
   flai serve agent show      # a harness --program or an agent command with an old path
   flai serve import list     # import folders: flai serve import remove the old ones, add the new
   ```

4. Clone each project, or put it back from its bundle ([restore.md](restore.md#flai), step 4), and in each, register it and turn on again the host actions you want for it (`flai serve project add` registers it without starting the dashboard):

   ```bash
   flai dashboard
   flai serve enable push     # and each other action you had on for it
   flai serve checks show     # its checks: commands with an old path, and where each came from
   flai check --strict
   ```

   A project's own checks on the host are keyed by its main checkout. When the project is now at another path, the entry under the old one is read for no project: name its checks again with `flai serve checks set` and `flai serve checks timeout` ([the checks host action](../index.md#the-checks-host-action-s-0082)).

5. Agents that reach flai's MCP server over HTTP are given the new address and token (`flai mcp status`, `flai mcp token`).

Ready stories have had no agent on this machine, so with the `agent` action on, each is started once, in pull order, as the in-progress limit and review allow.

### flaiover

Nothing moves: the first `flai dashboard` on the new machine starts a container of its own. With the two secrets carried over, the old login link opens it; otherwise it makes new ones and prints a new link. Stop the old machine's container (`flai dashboard stop` in each project, or `docker stop flaiover`) and remove its image ([delete.md](delete.md#flaiover)).

## A project to another folder on the same machine

1. In the project, before moving it: `flai serve project remove .` (which leaves the dashboard running for your other projects; `flai dashboard stop` also stops it if this was the last), and `flai serve disable <action>` for each host action on for it (`flai serve actions` lists them). Note its checks with `flai serve checks show`.
2. Move it, then reconnect its story worktrees, which git links by absolute path:

   ```bash
   mv ~/git/my-project ~/work/my-project && cd ~/work/my-project
   git worktree repair .flai-cache/worktrees/*
   git worktree list          # every worktree under the new path
   ```

   With `worktrees.relative_paths` on, worktrees made since then need no repair; it has a cost, in [the flai guide](../../users/flai.md#relative-worktree-links-opt-in).
3. Register it again, and enable its host actions again: `flai serve project add` (or `flai dashboard`), `flai serve enable <action>`. Its own checks on this host were keyed by the old folder, so name them again with `flai serve checks set` and `flai serve checks timeout`; `flai serve checks show` in the new folder says what applies now. Forgot step 1? `flai serve project list` shows the old folder as not served because it is gone; `flai serve project remove <key>` takes it out, and then `add` in the new folder is not refused for its key.

## A project to a newer template

In the project, on a clean tree:

```bash
flai upgrade --dry-run     # what would be added, merged, replaced, or conflict
flai upgrade               # decide each conflict: keep, replace, or diff
flai check --strict
git diff --stat            # one reviewable change; commit it
```

`flai upgrade` applies the template's newest release, or the one `--ref` names, and records it in `system-flow.yaml` ([ADR-0103](../../../design/adrs/0103-flai-new-import-and-upgrade-follow-the-template-s-releases-the-newest-version.md)). In a script, pass `--ref <tag>`: when `system-flow.yaml` was edited to name another release, a run without a terminal exits 1 rather than choose, and `--keep-all` never overwrites a project's edit. A project assembled by hand, with no `system-flow.lock.yaml`, runs `flai upgrade --relock` first. How files are classified is in [the flai guide](../../users/flai.md#upgrade-to-a-newer-template). Updating flai itself does not upgrade a project.

### On its own branch, file by file

A session keeps main as it is until the upgrade lands, in one merge commit ([ADR-0398](../../../design/adrs/0398-an-assisted-template-upgrade-runs-as-a-session-on-its-own-branch-and-worktree.md)). Each command works on the main checkout, from wherever in the repository it runs.

1. On a clean main checkout, on the project's main branch, start it. It cuts the branch `template-upgrade/v<to>` from main, applies the template in the worktree `.flai-cache/upgrade/worktree` as `flai upgrade --replace-all` does, commits that, and lists each changed file, pending:

   ```bash
   flai upgrade start             # or --ref <tag>
   ```

2. Read each file's status, its class, and its lines per class:

   ```bash
   flai upgrade status
   ```

3. In the worktree, put back what the project had changed in each file. The start took the template's file, and `.flai-cache/upgrade/project/<path>` holds the project's as main had it; `flai upgrade diff <path>` in the main checkout shows each line's provenance.

4. Approve each file as it is on disk, one by one or all at once. A file changed after its approval goes back to pending:

   ```bash
   flai upgrade approve CLAUDE.md design/conventions/git.md
   flai upgrade approve --all
   ```

5. Finish. It refuses while a file is pending. It commits the worktree with the manifest's template fields and the lock, merges main into the branch if main moved, runs `flai check --strict`, and lands the branch on main with `git merge --no-ff`, subject `chore: upgrade the template from v<from> to v<to>`. When the merge of main conflicts on a path, that path goes back to pending and finish stops; so does a check finding. Fix it in the worktree, approve the file, and finish again.

   ```bash
   flai upgrade finish            # --trailer "Co-Authored-By: ..." for each trailer line
   ```

6. Review the merge commit, then push it as the project publishes; finish pushes nothing. The session's record stays in `.flai-cache/upgrade/finished/v<to>.json`.

To drop the upgrade at any step, abandon it. It removes the worktree, the branch, and the session's state, and main is as it was:

```bash
flai upgrade abandon
```

#### When start or finish says the main checkout is not on main

Both refuse and change nothing while the main checkout is on another branch, such as a `template-upgrade` left from an upgrade done by hand, or on no branch ([ADR-0418](../../../design/adrs/0418-a-template-upgrade-session-starts-and-finishes-only-on-the-project-s-main.md)). On the dashboard, [Ops › Main checkout](../../users/flaiover.md#main-checkout) lists the commits main lacks and puts the checkout back on main: **Take them to main** brings main to all of them, when main has none of its own since and no story's branch holds any, and **Leave them on the branch** keeps them there. Then go on at step 4. To take only some of the commits, when main has moved on, or when a story's branch was cut or synced from the old branch and holds them, put it right in this order, in the main checkout. Where the refusal names another branch than `main`, use that one. On no branch, a detached HEAD, give its commits one first with `git switch -c old-work`, and use that name for the old branch below.

1. See what main lacks. Decide whether each commit belongs on main:

   ```bash
   git log --oneline main..HEAD
   ```

2. See what is uncommitted, flai's own files under `wip/` among it. Git carries these files over in the next step, or refuses to switch and names those that differ between the branches. Commit those on the old branch first, and take that commit too in step 3:

   ```bash
   git status --short
   ```

3. Go back to main. Then merge the old branch when main should have all its commits, or take only the commits that belong there. Leave out what a story's agent committed for its story, which reaches main when you accept the story:

   ```bash
   git switch main
   git merge template-upgrade     # every commit on it
   git cherry-pick <commit>       # or one commit alone
   ```

4. Rename an old branch named `template-upgrade`, or any other the refusal names as in the way. Renaming keeps its commits. Delete it instead, with `git branch -d`, when you merged it. A branch with another name can stay as it is:

   ```bash
   git branch -m template-upgrade old-template-upgrade
   ```

5. Run `flai upgrade start`, or `flai upgrade finish`, again.

Renaming the old branch alone is not enough: the main checkout stays on it under its new name, and start refuses again.

Look at the open stories too. A sync rebases a story onto the branch checked out in the main checkout, so a story synced while that was the old branch may hold its commits, and would land them with its own. List what each holds beyond main, and take out what is not the story's before you accept it:

```bash
git log --oneline main..story/S-nnnn
```

## Work item IDs from three digits to four

A project made before IDs had four digits (`E-001`, `S-012`):

```bash
flai migrate ids --dry-run
flai migrate ids
flai check --strict
```

Every item and narrative is renamed with `git mv` and every reference in the project's folders and root files rewritten. Commit the result as one change.

## Host settings a project now holds, into each project's manifest

Some settings that were the host's are now each project's own, in its `system-flow.yaml`; `agent.auto_restarts` is the first. `flai migrate settings` copies the host's value into each project the host serves, as one commit per project ([ADR-0371](../../../design/adrs/0371-flai-migrate-settings-copies-a-host-setting-that-a-project-now-holds-into-each.md)). Run it in your own shell: `flai guard` refuses the writing form to every agent `flai serve` started.

1. List each such setting, the host's value, and each served project's own value, or unset, or why its manifest cannot be read. The served projects are the registered ones and those under the host's import folders. When the host sets a key that some project leaves unset, the last line names the command to run:

   ```bash
   flai migrate settings
   ```

2. Look at what the migration would do. It names each write and commit, and each project it would leave or refuse, and changes nothing:

   ```bash
   flai migrate settings agent.auto_restarts --dry-run
   ```

3. Run it. In each served project that does not set the key, it writes the host's value as `flai manifest set` does and commits `system-flow.yaml` alone in the main checkout, whatever the manifest's `autocommit` says. A project that sets its own value is left as it is. When the host does not set the key, nothing is written.

   ```bash
   flai migrate settings agent.auto_restarts
   ```

   A project whose `system-flow.yaml` has uncommitted changes, that is not a git repository, or whose manifest does not parse or holds an invalid value is refused and named, with nothing written there; the others go on, and the command exits 1. Commit or fix that project's manifest, then run the command again: projects already migrated are left as they are.

4. Review each project's commit, `chore: set <key> to <value> from the host configuration (flai migrate settings)`, and publish it as that project publishes: its own `git push` or its publish flow.

The host's value is left as it is. It stays the fallback default: a project's own value wins, then the host's, then 2 ([ADR-0368](../../../design/adrs/0368-a-project-s-manifest-names-agent-auto-restarts-which-flai-serve-reads-over-the.md)). A project that later unsets its value falls back to the host's again.

## Across a release that changed how things are kept

| Story | What changed | What to do |
|-------|--------------|------------|
| S-0076, flaiover 0.22 | MCP moved from the dashboard's `/mcp` to `flai mcp` on the host | [MCP over HTTP](../index.md#mcp-over-http) |
| S-0077 | The dashboard no longer mounts the repository or holds a push key; everything goes through `flai serve` | [Upgrading from a release that mounted the repository](../index.md#upgrading-from-a-release-that-mounted-the-repository) |
| S-0080 | One container, `flaiover`, and one login token serve every project, instead of one per project | [Upgrading from one container per project](../index.md#upgrading-from-one-container-per-project) |
| S-0387, flai 1.50.1 | `flai serve` checks for a newer flai release every minute, and upgrades the host or asks you; a host older than it does not follow releases | Run `flai host upgrade` once ([Keeping the host's flai current](../index.md#keeping-the-hosts-flai-current)) |

Each is done once, in this order, and only by a machine that ran a release from before the story; the changelog of each release names the stories it carries.
