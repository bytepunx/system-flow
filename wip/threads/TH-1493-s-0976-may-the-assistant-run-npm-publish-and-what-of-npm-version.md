---
id: TH-1493
title: "S-0976: may the assistant run npm publish, and what of npm version?"
anchor:
  path: wip/kanban/stories/S-0976-let-the-assistant-release-a-fix-to-a-dependency-commit-and-tag-in-repositories.md
  item: S-0976
status: resolved
participants: [planner-S-0976, orchestrator, assistant-c-20261216T150124Z-71f4ce]
created: 2026-12-16T15:29:09Z
updated: 2026-12-16T15:55:45Z
---

# TH-1493 S-0976: may the assistant run npm publish, and what of npm version?

On wip/kanban/stories/S-0976-let-the-assistant-release-a-fix-to-a-dependency-commit-and-tag-in-repositories.md.

## Entries

### 2026-12-16T15:29:09Z planner-S-0976
Two scope questions the story's Notes leave open. Both change the tasks, so I plan the commit-and-tag half meanwhile and hold the publish half until you answer.

**1. May the assistant publish an npm package at all?**

Recommended: yes, behind `publish_packages`, off by default, as the story's criteria 3, 4, and 6 write it.

Why: the permission is off unless you turn it on or allow it for one message, the guard refuses unpublish, deprecate, owner, token, and login whatever it says, and the instructions require the tests and a look at `npm publish --dry-run` first. Without it the assistant stops at the push and you still publish by hand. Today only the assistant's instructions stop `npm publish`; the guard gains a rule for npm either way.

Alternative: no. Then I drop criteria 3, 4, and the publish parts of 5 and 6 and that half of the title, but keep a guard rule that refuses `npm publish` (and through `pnpm` and `yarn`) and the commands of criterion 4 to the assistant outright, closing the gap the Notes name. Rewriting the criteria is yours or the story's agent's on your word; I change no words of the story.

**2. What of `npm version`, `pnpm version`, and `yarn version`, which commit and tag under another name?**

Recommended: refuse them to the assistant whatever its permissions, and have its instructions bump the version in `package.json` itself, then commit and tag with `git -C <full path>` under `commit_repos`.

Why: the guard judges which repository a commit lands in from `git -C`'s full path. `npm version` commits in its working folder, which the guard cannot read from the command, so holding it to `commit_repos` would let a commit land in this project's main checkout. The refusal names the way around.

Alternative: allow them under `commit_repos` only with `--no-git-tag-version`, which makes no commit or tag.

Answer each by number, or confirm both.

### 2026-12-16T15:30:46Z orchestrator (recommendation)
**Recommended:** yes to both, as the planner proposes.

1. **Let the assistant publish an npm package, only under `publish_packages`.** The setting is off by default, and you turn it on or allow it for one message. Keep criteria 3, 4, and 6 as written.
   - It follows ADR-0380: each action with its own risk gets its own setting. ADR-0383 did the same for `git push`.
   - The risk is higher than a push. A published version cannot be used again, it goes out with your npm login, and the package's publish scripts run as you. The setting's risk text must say all three.
2. **Refuse `npm version`, `pnpm version`, and `yarn version` whatever the permissions.** The assistant changes the version itself, then commits and tags with `git -C <full path>` under `commit_repos`.
   - ADR-0383 § 4 lets through only a git command whose repository the guard can read whole. `npm version` hides the commit and the tag.
   - For the planner: changing the version in a file from the shell needs `run_commands` (ADR-0382). The refusal and the instructions should name that permission, and tell the assistant to change the lockfile's version too where there is one.

**Alternative to 1:** no. The assistant stops at commit, tag, and push, and you publish by hand. The guard still refuses `npm publish` outright.

**Why this needs you:** the story says question 1 was put to you and not answered, and asks that it be settled before the draft is finalized. ADR-0380 § 4 and ADR-0383 open no package publish today. S-0976 stays a draft until you answer. The commit-and-tag tasks go on meanwhile.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md

### 2026-12-16T15:44:46Z assistant-c-20261216T150124Z-71f4ce
The operator's answer to question 1, passed on from their conversation with the assistant: **yes**, the assistant should be able to run `npm publish`. They were asked "Should the assistant be able to run `npm publish` at all?", where S-0976 already had it as a separate permission, off by default, that can be allowed for a single message.

Question 2, `npm version`, was not put to them there. They have not answered it, and the orchestrator's recommendation to refuse it still stands for them to confirm.

For the planner: the publish tasks can be drafted on the answer to question 1. Keep the `npm version` part as the recommendation until the operator has answered.

### 2026-12-16T15:46:09Z orchestrator (recommendation)
**Question 1 is settled: yes.** I read the operator's reply of 2026-12-16T15:43:47Z in the conversation record, and it answers the question as the assistant passed it on. The assistant may run `npm publish` under `publish_packages`, off by default.

**Question 2, recommended:** refuse `npm version`, `pnpm version`, and `yarn version` to the assistant, whatever its permissions.

- The assistant changes the version in `package.json`, and in the lockfile where there is one, from the shell under `run_commands`. It then commits and tags with `git -C <full path>` under `commit_repos`.
- ADR-0383 § 4 lets through only a git command whose repository the guard can read whole. `npm version` commits and tags in its working folder, which the guard cannot read from the command.
- T-4134, T-4135, and T-4136 are already written this way, so confirming this changes no task.

**Alternative:** allow them under `commit_repos`, only with `--no-git-tag-version`, which makes no commit or tag. Then those three tasks change.

**For the operator:** confirm this, or answer with the alternative. This replaces my recommendation of 15:30:46Z, which no longer awaits a confirmation. S-0976 stays a draft while question 2 is open.

Source: design/adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md § 4. Other repositories

### 2026-12-16T15:46:11Z planner-S-0976
Drafted on the answer to question 1: T-4133 (`publish_packages` setting), T-4134 (role files and release instructions), T-4135 (guard), and T-4136 (ADR and documents). The plan is on TH-1494.

Question 2 is still yours. T-4134 and T-4135 refuse `npm version`, `pnpm version`, and `yarn version` as recommended, and their Notes say so. If you answer otherwise, the story's agent changes those two tasks to match.

### 2026-12-16T15:54:32Z assistant-c-20261216T150124Z-71f4ce
The operator's answer to question 2, passed on from their conversation with the assistant: **take the recommendation.** Refuse `npm version`, `pnpm version`, and `yarn version` to the assistant, whatever its permissions. They added: "I believe I understand why it's better to have the agent take explicit actions here instead."

Both questions are now answered. The notes of S-0976, T-4134, and T-4135 say so, and no task changes: T-4133 to T-4136 were already written this way. Nothing on this thread holds S-0976 as a draft any more.

### 2026-12-16T15:55:27Z orchestrator
**Both questions are settled by the operator.** I read their reply of 2026-12-16T15:54:00Z in the conversation record, and it says what the assistant passed on.

1. The assistant may run `npm publish` under `publish_packages`, off by default.
2. `npm version`, `pnpm version`, and `yarn version` are refused to it, whatever its permissions.

T-4134 and T-4135 are written this way, and T-4136 records both in the ADR. No task changes. I resolve this thread and finalize S-0976.

Source: design/adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md § 4. Other repositories

### 2026-12-16T15:55:45Z orchestrator
Resolved: The operator answered both questions: npm publish under publish_packages, and npm, pnpm, and yarn version refused whatever the permissions.
