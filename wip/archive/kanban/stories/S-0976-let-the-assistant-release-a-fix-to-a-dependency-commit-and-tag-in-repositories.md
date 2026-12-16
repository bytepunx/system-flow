---
id: S-0976
type: story
nature: feature
title: "Let the assistant release a fix to a dependency: commit and tag in repositories outside the project, and publish an npm package, each under a permission of its own"
status: done
owner: alex
created: 2026-12-16T15:18:59Z
updated: 2026-12-16T17:51:01Z
transitions:
  - to: ready
    at: 2026-12-16T15:56:07Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-16T15:56:13Z
    by: agent-S-0976
  - to: review
    at: 2026-12-16T17:48:36Z
    by: agent-S-0976
  - to: done
    at: 2026-12-16T17:51:01Z
    by: orchestrator
tags: [cli]
topics: [assistant, release]
touches: [flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, flai/internal/guard/push.go, flai/internal/guard/push_test.go, flai/internal/guard/assist_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_tables.go, flai/cmd/assistant.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/operators/settings.md, design/adrs/README.md, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, template/CHANGELOG.md, flai/internal/guard/commit.go, flai/internal/guard/commit_test.go, flai/internal/guard/npm.go, flai/internal/guard/npm_test.go, flai/internal/guard/call.go, design/adrs/0386-the-operator-s-assistant-commits-and-tags-with-git-in-repositories-outside-this.md, design/issues/I-0497-flai-test-and-flai-verify-show-only-the-first-failure-a-go-test-reports-and-do.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6753
  priced_by: harness
  turns:
    - day: 2026-12-16
      test_runs: 4
      work: 48
  subagents:
    - type: general-purpose
      runs: 5
      calls: 39
      cost: 3.9016
      last: 2026-12-16T16:24:55Z
  models:
    - model: claude-opus-5-5
      input: 12116
      output: 176490
      cache_read: 14678644
      cache_write: 1749597
      cost: 17.1035
  strategic:
    - kind: planner
      seconds: 41
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 8
          output: 1946
          cache_read: 538436
          cache_write: 8945
          cost: 0.2182
    - kind: orchestrator
      seconds: 352
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 82
          output: 635
          cache_read: 3279845
          cache_write: 620141
          cost: 1.3949
        - model: claude-sonnet-5-5
          input: 14
          output: 72
          cache_read: 201153
          cache_write: 69192
          cost: 0.2269
cost_of_delay:
  inputs:
    penalty_per_week: 100
    by: orchestrator
    at: 2026-12-16T15:30:20Z
  value: 100
  by: planner-S-0976
  at: 2026-12-16T15:30:38Z
forecast:
  duration: 1h45m
  delivery: 2026-12-16T18:54:00Z
  basis: "flai forecast's 1h14m (117 s per unit of size over 182 done feature stories on claude-opus-5-5, size 38), raised to 1h45m: S-0974 spent 1h03m in progress for one permission and one command family, and this story adds two permissions and two, git add, commit, and tag, and npm, pnpm, and yarn publish."
  by: planner-S-0976
  at: 2026-12-16T15:30:38Z
finalized:
  by: orchestrator
  at: 2026-12-16T15:55:46Z
---
# S-0976 Let the assistant release a fix to a dependency: commit and tag in repositories outside the project, and publish an npm package, each under a permission of its own

## Goal

When a story waits on a fix in a package the operator maintains in another repository, the operator can have the assistant carry the fix through: clone, change, commit, tag, push, and publish. Cloning, changing files from the shell, and pushing are open to it since E-0039 ([ADR-0381](../../../design/adrs/0381-the-operator-s-assistant-clones-a-repository-with-git-clone-and-imports-one.md), [ADR-0382](../../../design/adrs/0382-the-assistant-s-shell-commands-write-files-in-any-folder-only-while-run.md), [ADR-0383](../../../design/adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md)). Committing and tagging are refused in every repository, and its instructions forbid publishing a package, so the work stops between the change and the push.

## Acceptance criteria

- [x] `roles.assistant.permissions.commit_repos` is a setting, off by default and the assistant's alone. While it is on, or allowed for the message, the assistant runs `git add`, `git commit`, and `git tag` in a repository outside this project's main checkout and its story worktrees, named by its full path with `git -C`. While it is off each is refused, naming the setting.
- [x] Whatever its permissions, the assistant is refused a commit or a new tag in this project's main checkout or a story's worktree, `git commit --amend`, a commit that skips the repository's hooks, and a tag that is moved or deleted, each refusal saying why.
- [x] `roles.assistant.permissions.publish_packages` is a second setting, off by default and the assistant's alone. While it is on, or allowed for the message, the assistant publishes the npm package in a folder outside this project, named by its full path. While it is off `flai guard` refuses `npm publish`, and the same through `pnpm` and `yarn`, naming the setting.
- [x] Whatever its permissions, the assistant is refused the commands that take back a published version or change the operator's npm account, such as `npm unpublish`, `npm deprecate`, `npm owner`, `npm token`, and `npm login`.
- [x] `flai manifest set` writes both settings, `settings.get` lists each with its meaning and its risk, the assistant's Settings tab shows a switch for each, and the message box offers each for one message while it is off.
- [x] The assistant's instructions have it run the repository's tests and look at what a publish would send before it publishes, publish only the package and version the operator asked for, and report a publish that npm refuses, such as for a login or a one-time password, as it failed.
- [x] The three copies of the assistant's role file grant both permissions and stay equal, an ADR refining ADR-0380 and ADR-0383 records the decision, and `design/system/strategic-agents.md`, `docs/users/flai.md`, and `docs/operators/settings.md` describe it.

## Tasks
- T-4130 Add commit_repos to the assistant's permissions in the manifest and its settings
- T-4131 Grant git add, commit, and tag outside the project in the assistant's role files under commit_repos
- T-4132 Hold the assistant's git add, commit, and tag to commit_repos in flai guard, and refuse amends, skipped hooks, moved tags, and commits in the project
- T-4133 Add publish_packages to the assistant's permissions in the manifest and its settings
- T-4134 Grant npm publish outside the project in the assistant's role files under publish_packages, with how to release a fix
- T-4135 Hold the assistant's npm, pnpm, and yarn publish to publish_packages in flai guard, and refuse unpublish, account commands, and version
- T-4136 Record the commit_repos and publish_packages decision in an ADR and document both permissions

## Notes

### Decided by the operator

The assistant may publish an npm package, under a permission of its own. The operator said so on 2026-12-16, in the conversation this story came from. `npm version`, `pnpm version`, and `yarn version` are refused to it whatever its permissions: it changes the version itself, then commits and tags under `commit_repos` (TH-1493).

### Why two permissions

A commit or a tag in another repository can still be undone while it is only on the host. A published npm version cannot be used again, and reaches everyone who installs the package. The names `commit_repos` and `publish_packages` are proposals.

### What asked for it

authstar's S-0109 waits on haberdasher 2.0.1, a fix to its hash queue in `arobson/haberdasher`, and S-0111 waits on consequent-postgres 2.1.1. Both packages are the operator's own.

### For the planner

- `flai/internal/guard` has no rule for npm today, so only the assistant's instructions stop `npm publish`. The third criterion closes that too.
- A commit runs the other repository's hooks, and a publish its `prepublishOnly` and like scripts, as the operator, though `run_scripts` is off. The settings' risks should say so, as ADR-0383 does for `pre-push`.
- Left out: creating branches, opening pull requests, and registries other than npm's.
- S-0974 is the pattern to follow, and its touches are where this story's come from.

Written by the assistant at the operator's request. It has no forecast, cost of delay, or tasks yet.

### Planning

Seven tasks in five layers: T-4130; T-4131 and T-4133; T-4132 and T-4134; T-4135; T-4136. The plan thread is TH-1494. The publish tasks, T-4133 to T-4136, follow the operator's yes to TH-1493 question 1. T-4134 and T-4135 refuse `npm version`, `pnpm version`, and `yarn version` as the operator decided on question 2.

Touches, and where each came from. Every touch is a file, and no folder touch is kept.

- The 31 touches the story declared are kept: declared, from S-0974's touches, as its Notes say.
- `flai/internal/guard/commit.go` and `commit_test.go`: layout. The reading of `git add`, `commit`, and `tag`, as `push.go` reads `git push` since S-0974; T-4132 names them.
- `flai/internal/guard/npm.go` and `npm_test.go`: layout. The guard's new rule for `npm`, `pnpm`, and `yarn`; T-4135 names them.
- `flai touches suggest` ranked `docs/operators/index.md`, `design/system/workflow.md`, the dashboard's documents, `flai/internal/manifest/manifest.go`, and `flai/internal/harness/` by co-change. None is predicted: the dashboard's switches and the message box's offers are drawn from `settings.get` and `assistant.list`, as they were for `publish_repos`, and the assistant's permissions live in `manifest_roles.go`.

Figures:

- Forecast 1h45m, delivery 2026-12-16T18:54:00Z. `flai forecast` gave 1h14m: 117 s per unit of size over 182 done feature stories on claude-opus-5-5, times size 38 (7 criteria, 31 touches), third in the pull order. Raised because S-0974 spent 1h03m in progress for one permission and one command family read by the guard, and this story adds two of each. Delivery is flai's 18:23 moved by the 31 minutes added.
- Cost of delay 100 USD a week, as `flai cod` gives it from the operator's `penalty_per_week` of 100 (TH-1492). The story has no epic and no other input.

No `after`: the story reads no output of an open story. S-0974, whose guard rules and permission it extends, is done.

### Accepted by the orchestrator

- Verified: 4d669dad8832e80e72e60ae683e99907a90c1175
- At: 2026-12-16T17:51:01Z

Verdict: meets all seven acceptance criteria at 4d669dad8832e80e72e60ae683e99907a90c1175, where the close-out passed every step; no blocking finding

- 1: flai/internal/manifest/manifest_roles.go, flai/internal/roles/conditions.go, flai/internal/guard/commit.go, flai/internal/guard/push.go, flai/internal/guard/commit_test.go, flai/internal/guard/assist_test.go
- 2: flai/internal/guard/commit.go, flai/internal/guard/commit_test.go
- 3: flai/internal/manifest/manifest_roles.go, flai/internal/guard/npm.go, flai/internal/guard/npm_test.go
- 4: flai/internal/guard/npm.go, flai/internal/guard/npm_test.go
- 5: flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/manifest/manifest_test.go, flai/cmd/assistant.go, flai/cmd/guard.go
- 6: flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md
- 7: flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, design/adrs/0386-the-operator-s-assistant-commits-and-tags-with-git-in-repositories-outside-this.md, design/system/strategic-agents.md, docs/users/flai.md, docs/operators/settings.md
