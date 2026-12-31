---
id: T-4725
type: task
nature: improvement
title: main.status reads the main checkout's branch, its remote, the stashes flai made, and the story branches left on origin
status: done
parent: S-1096
owner: alex
created: 2026-12-30T13:04:05Z
updated: 2026-12-31T13:59:22Z
transitions:
  - to: ready
    at: 2026-12-31T13:52:06Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T13:52:07Z
    by: system-flow
  - to: done
    at: 2026-12-31T13:59:21Z
    by: system-flow
stream: S-1096
tags: [cli, dashboard]
touches: [flai/internal/hostapi/main_status.go, flai/internal/hostapi/main_status_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/guard_tables.go, flaiover/src/lib/server/agent.ts, flai/internal/release/remote.go]
after: [T-4724]
usage:
  source: log
  seconds: 434
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 962
      output: 9076
      cache_read: 996259
      cache_write: 51071
      cost: 0.7932
---
# T-4725 main.status reads the main checkout's branch, its remote, the stashes flai made, and the story branches left on origin

## Work

After T-4724, since both change `internal/hostapi` and its method lists (D-0690). The writes and the pages that follow read this answer.

`main.status`, a read under no host action, in `main_status.go`, answers what the clone alone says, asking no remote:

- the branch checked out, the project's main branch by S-1095's rule, whether the two are the same, and whether a rebase or a merge waits there;
- off main, the commits the branch has that main lacks, each with its hash and subject and whether it changes a file under the `wip` folder, and whether main can be fast-forwarded to them;
- the remote's name and URL, with any credential in the URL left out, or that there is none;
- each stash `main.stash` made, found by its name `flai: <hold> hold for <story> at <time>`, with its commit, its hold, story, time, and paths, newest first, and no other stash;
- each story branch the clone knows on origin whose story is done or cancelled, with its commit.

Add it to the lists a host read joins (D-0612): `guard.HostAPIReads`, the good and refused tables in `writes_test.go` and `reads_test.go`, `guardreads_test.go`, `REQUIRED_METHODS`, and `METHOD_RELEASES`.

## Done when

- Real-git tests cover a checkout on main with a remote, one on a leftover branch whose commits main lacks, one of whose commits changes `wip`, and one that main has diverged from.
- Tests cover a detached HEAD, no remote, a URL that holds a password, a stash the operator made by hand, no stash at all, a folder with no git, and a git command that fails, whose error is answered and not read as nothing to show.
- `flai test` passes on the files, and so does `flai test --suite integration-changed`.

## Notes
