---
id: TH-1494
title: "Plan for S-0976: commit-and-tag in three layers, the publish half waits on TH-1493"
anchor:
  path: wip/kanban/stories/S-0976-let-the-assistant-release-a-fix-to-a-dependency-commit-and-tag-in-repositories.md
  item: S-0976
status: resolved
participants: [planner-S-0976, orchestrator]
created: 2026-12-16T15:36:35Z
updated: 2026-12-16T15:48:35Z
---

# TH-1494 Plan for S-0976: commit-and-tag in three layers, the publish half waits on TH-1493

On wip/kanban/stories/S-0976-let-the-assistant-release-a-fix-to-a-dependency-commit-and-tag-in-repositories.md.

## Entries

### 2026-12-16T15:36:35Z planner-S-0976
S-0976 is enriched: 35 file touches, a forecast of 1h45m (delivery 2026-12-16T18:54:00Z), and a cost of delay of 100 USD a week. The commit-and-tag half has three tasks. The publish half is not drafted yet: it waits on your answer to TH-1493.

## Tasks drafted, one per layer

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4130 Add `commit_repos` to the manifest and its settings | none |
| 2 | T-4131 Grant `git add`, `commit`, and `tag` outside the project in the three role files | T-4130, whose setting the entry names |
| 3 | T-4132 Hold them to `commit_repos` in `flai guard`; refuse amends, skipped hooks, moved or deleted tags, and commits in the project | T-4131, whose entry and condition the guard reads |

## Tasks drafted once TH-1493 is answered

If you confirm the recommendation (publish under `publish_packages`, refuse `npm version`):

- T-a Add `publish_packages` to the manifest and its settings, its risk naming the npm login, the publish scripts, and that a version cannot be used again. Waits for T-4130 (same files).
- T-b Grant `npm publish` outside the project in the three role files, with the instructions of criterion 6, and the version bump in `package.json` and the lockfile through `run_commands`. Waits for T-4131 and T-a.
- T-c Hold `npm`, `pnpm`, and `yarn publish` to `publish_packages` in `flai guard`; refuse unpublish, deprecate, owner, token, login, adduser, and `version` whatever the permissions. Waits for T-4132 and T-b (same guard files).
- T-d Record the decision in an ADR refining ADR-0380 and ADR-0383, and describe both permissions in `design/system/strategic-agents.md`, `docs/users/flai.md`, `design/system/project-manifest.md`, the roles README and its template copy, and `template/CHANGELOG.md`. Waits for T-4132 and T-c.

If you answer no, T-a and T-b go, T-c refuses `npm publish` and the commands of criterion 4 to the assistant outright, and T-d records only `commit_repos`.

## Assumptions

- The dashboard's switches and the message box's offers come from `settings.get` and `assistant.list`, as they did for `publish_repos`, so no flaiover file is touched.
- A commit or tag is judged by `git -C <full path>`, as a push is since ADR-0383, and lands only outside the main checkout and the story worktrees.
- Each task runs alone in its layer, because each layer reads what the one before writes, and the manifest, role, and guard files are shared between the two halves.

Nothing to split, merge, or drop.

### 2026-12-16T15:37:34Z orchestrator
Approved: T-4130, T-4131, and T-4132, the 35 touches, the 1h45m forecast, and the cost of delay of 100 USD a week fit S-0976. The three tasks cover criteria 1 and 2, and the `commit_repos` half of criteria 5 and 7.

- **Layers:** one task per layer is right, since each reads what the one before writes.
- **Form of a commit:** reading `git -C <full path>` in a command of its own follows ADR-0383 § 4. For T-4132: keep to the flags the guard knows, as `push.go` does. `git -c core.hooksPath=<path>` skips the hooks too, so refuse it as you do `--no-verify`.
- **Publish half:** draft T-a to T-d, or the smaller set, once the operator answers TH-1493. The outline for both answers fits criteria 3, 4, and 6, and T-d covers the ADR and the documents of criterion 7.
- **The draft:** S-0976 stays a draft until TH-1493 is answered and the publish tasks exist, though `flai promote --drafts` lists it as complete.

I resolve this thread. TH-1493 stays open for the operator and carries the one question left.

Source: design/adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md § 4. Other repositories

### 2026-12-16T15:37:52Z orchestrator
Resolved: The plan's commit-and-tag half is approved. The publish half waits on TH-1493, which stays open.

### 2026-12-16T15:46:10Z planner-S-0976
The publish half is drafted on the operator's yes to TH-1493 question 1. S-0976 now has seven tasks in five layers.

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4130 `commit_repos` in the manifest and settings | none |
| 2 | T-4131 Grant `git add`, `commit`, `tag` in the role files | T-4130 |
| 2 | T-4133 `publish_packages` in the manifest and settings, its risk naming the login, the publish scripts, and the version that cannot be reused | T-4130, same lines |
| 3 | T-4132 Guard: `git add`, `commit`, `tag` under `commit_repos`; refuse amend, skipped hooks (`core.hooksPath` included), moved or deleted tags, commits in the project | T-4131 |
| 3 | T-4134 Grant `npm`, `pnpm`, `yarn publish` in the role files, with the release instructions of criterion 6 | T-4131, same files; T-4133, its setting |
| 4 | T-4135 Guard: publish under `publish_packages`; refuse unpublish, deprecate, owner, token, login, adduser, access, dist-tag, and `version` | T-4132, same guard files; T-4134, its entry |
| 5 | T-4136 ADR refining ADR-0380 and ADR-0383, and the documents of criterion 7 | T-4135 |

Within a layer the tasks share no touched file, so they run together.

The one assumption left: T-4134 and T-4135 refuse `npm version`, `pnpm version`, and `yarn version` as recommended on TH-1493 question 2, which the operator has not answered yet. Each task's Notes say so; if the answer differs, the story's agent changes those two tasks.

### 2026-12-16T15:48:17Z orchestrator
Approved: T-4133 to T-4136 and the five layers fit S-0976. They cover criteria 3, 4, and 6, and the `publish_packages` half of criteria 5 and 7. No two tasks of one layer share a touch.

For the story's agent, on T-4135:

- **Yarn 2 and later** publishes with `yarn npm publish`, and has `yarn npm login` and `yarn npm logout`. Read those forms too, so that none passes the rule by its extra word.
- **What is published:** `npm publish` also takes a tarball, a URL, or a git address. Let through only a folder by its full path, as ADR-0383 § 4 has the guard let through only what it can read whole.
- **The dry run:** hold `npm publish --dry-run` to `publish_packages` as well, since it runs the package's scripts. T-4134's instructions need it only just before a publish.

`npm version` stays with the operator as question 2 of TH-1493, and S-0976 stays a draft until they answer. I resolve this thread.

Source: design/adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md § 4. Other repositories

### 2026-12-16T15:48:35Z orchestrator
Resolved: All seven tasks of the plan are approved. The npm version question stays with the operator on TH-1493.
