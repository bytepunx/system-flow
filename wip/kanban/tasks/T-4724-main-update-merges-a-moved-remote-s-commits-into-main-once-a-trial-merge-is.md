---
id: T-4724
type: task
nature: improvement
title: main.update merges a moved remote's commits into main once a trial merge is clean, and the publish preview carries it as an action
status: done
parent: S-1096
owner: alex
created: 2026-12-30T13:03:51Z
updated: 2026-12-31T13:52:18Z
transitions:
  - to: ready
    at: 2026-12-31T13:52:12Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T13:52:12Z
    by: system-flow
  - to: done
    at: 2026-12-31T13:52:18Z
    by: agent-S-1096
stream: S-1096
tags: [cli, dashboard]
touches: [flai/internal/hostapi/main_update.go, flai/internal/hostapi/main_update_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/release/remote.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md]
after: [T-4723]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models: []
---
# T-4724 main.update merges a moved remote's commits into main once a trial merge is clean, and the publish preview carries it as an action

## Work

After T-4723, whose decisions it builds. This is the first instance of I-0490.

- **The method.** `main.update`, in `main_update.go`, under the `push` host action. It fetches the branch and the tags of the remote main tracks, merges the remote's branch into main's head in a scratch worktree under `.flai-cache`, and brings the main checkout to that merge with `git merge --ff-only`, which keeps uncommitted files. When main's head moved meanwhile, it tries once more. It answers the commits and the release tags taken, and says so in its run detail through the spec's `ran` (D-0803).
- **What it refuses**, changing nothing in the main checkout:
  - a merge that conflicts, naming the paths, and that it is settled in a shell;
  - a main checkout off main, by the check S-1095 adds in `flai/internal/storygit/projectmain.go`, or mid-rebase or mid-merge;
  - uncommitted files the merge would overwrite, named, with **Set the changes aside** for them;
  - no remote, or one that cannot be reached.
- **The kept answer.** `release.CheckRemote` keeps the remote's answer for a minute. Ask afresh after the merge, so that the publish banner clears at once.
- **The action.** `actions.TakeRemote`, labelled **Take the remote's commits**, asked first, followed through `run.status`. It lands with the method (D-0800).
- **The preview.** `RemoteTags` carries the action while the clone lags, and `publish.preview` serves it with its host action. `fix` stays for a reader in a shell.
- **The method's lists** (D-0612): the write table, `contract_test.go`, `guardreads_test.go`, `REQUIRED_METHODS`, and a `METHOD_RELEASES` row with the release `flai release --pending --dry-run` gives. Register it where S-1092 puts a new method, if that story has landed.

## Done when

- A real-git test reproduces the issue: the remote's main gained a commit and a release tag, `flai release --pending` refuses, `main.update` runs, and the publish then goes through with nothing forced.
- Real-git tests cover each refusal above and show that main's head, the working files, and the list of worktrees are as before.
- Tests cover main moving during the trial, a remote that is ahead only by tags, a remote with nothing new, and the `push` host action off.
- `flai test` passes on the files, and so does `flai test --suite integration-changed`, since no close-out runs the real-git tests.

## Notes
