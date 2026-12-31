---
id: T-4728
type: task
nature: improvement
title: main.remote adds the project's origin, and forge.branch_delete deletes a story's branch from origin at the commit shown
status: done
parent: S-1096
owner: alex
created: 2026-12-30T13:04:32Z
updated: 2026-12-31T14:17:44Z
transitions:
  - to: ready
    at: 2026-12-31T14:11:11Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T14:11:11Z
    by: system-flow
  - to: done
    at: 2026-12-31T14:17:15Z
    by: system-flow
stream: S-1096
tags: [cli, dashboard]
touches: [flai/internal/hostapi/main_remote.go, flai/internal/hostapi/main_remote_test.go, flai/internal/hostapi/forge_branch.go, flai/internal/hostapi/forge_branch_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/actions/action.go, flai/internal/actions/action_test.go, flaiover/src/lib/server/agent.ts, design/system/flai-cli.md, flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/main_update.go, flai/internal/hostapi/main_update_test.go, docs/users/flai.md]
after: [T-4727]
usage:
  source: log
  seconds: 364
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 947
      output: 8940
      cache_read: 981400
      cache_write: 50309
      cost: 0.7813
---
# T-4728 main.remote adds the project's origin, and forge.branch_delete deletes a story's branch from origin at the commit shown

## Work

After T-4727, since both add writes to the same lists in `internal/hostapi` (D-0690). If the operator splits the story on the plan's thread, this is the task that leaves it.

**`main.remote`**, under the `push` host action, takes a URL.

- It reads the URL's branches first, then runs `git remote add origin`, fetches, and has main track origin's branch of the same name when there is one. It pushes nothing.
- It takes an `https` or `ssh` URL, or the `user@host:path` form. It refuses any other transport, such as `ext::`, which runs a command; a value that begins with `-`; and a URL that holds a password or a token, which would be written to git's configuration and flai's journal.
- It refuses a project that has an origin, naming its URL, and a URL git cannot read, adding nothing.
- No constructor makes it, since a button cannot supply the URL, as for `assistant.send`.

**`forge.branch_delete`**, under the `forge` host action, takes a story and the commit its branch on origin was shown at.

- It deletes only `story/S-nnnn`, with a lease on that commit, so that a branch someone pushed to since is kept.
- It takes a story that is done or cancelled, and an open one whose branch on origin holds commits the local branch lacks, which is row A24. It refuses any other open story.
- A branch origin no longer has is an answer, not a failure, and the clone's record of it goes.
- `actions.DeleteOriginBranch`, labelled **Delete the branch on origin**, asks first and names the commit. It lands with the method (D-0800).

Add both to the lists D-0612 names, and to the descriptions of the `push` and `forge` host actions in `writes_actions.go`.

## Done when

- Real-git tests with a bare repository as the remote add an origin that has main, and one that is empty, and delete a story's branch at the commit shown.
- Tests cover each refusal above and show that no remote was added and no branch deleted, with a branch that moved since it was shown among them.
- Tests cover origin unreachable, git's credentials refused, and each host action off.
- No answer, refusal, or journal line holds a credential given in a URL.
- `flai test` passes on the files, and so does `flai test --suite integration-changed`.

## Notes
