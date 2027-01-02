---
id: D-0729
title: storygit cannot import verify or cmd, since verify imports storygit, so the sync's install run type and hook live in storygit and verify.InstallRun aliases them
kind: decision
sources: [S-0914, S-1137]
topics: [go, flai, git, code]
paths: [flai/internal/storygit/install.go, flai/internal/storygit/sync.go, flai/internal/verify/install.go, flai/internal/agreement/agreement.go, flai/internal/threads/acceptask.go, flai/domains.yaml]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0729 storygit cannot import verify or cmd, since verify imports storygit, so the sync's install run type and hook live in storygit and verify.InstallRun aliases them

S-0914 made `flai stream sync` and `flai task done`'s sync run a sub-project's install command after the rebase ([ADR-0354](../adrs/0354-flai-stream-sync-and-flai-task-done-s-sync-run-a-sub-project-s-install-command.md)). The runner was first written in `flai/internal/verify`, which `flai accept` already used. But the sync lives in `flai/internal/storygit`, and `verify` imports `storygit`, so `storygit` cannot call `verify` or `cmd`.

S-0914's narrative records the plan (`wip/archive/agents/S-0914.md`, Decisions):

```text
storygit cannot import verify (verify imports storygit) or cmd, so the runner moves to verify and storygit takes an InstallFunc as it takes Fix.
```

And then:

```text
T-3886 then moved the run type down into storygit, since the sync needs its LogAttrs and storygit cannot import verify; verify keeps InstallRun as an alias, and the verify.CommandLine wrapper was dropped in favour of storygit.CommandLine.
```

So `storygit.InstallRun`, `storygit.CommandLine`, and the hook type `storygit.InstallFunc` live in `flai/internal/storygit/install.go`. `SyncOptions.Install` takes the hook. `verify.SyncInstall` builds it from the manifest's projects, and `verify.InstallRun` is a type alias. Code that both the sync and `flai accept` need goes in `storygit`, or is passed in as a func, as `Fix` is. D-0447 records the same cycle with `issues`.

`storygit` also imports `threads`, so `threads` cannot read git through it. S-1137 met this with the delegate's agreement to an acceptance, which is an entry on a thread judged against a story's branch. From its Decisions (`wip/archive/agents/S-1137.md`):

> `storygit` imports `threads`, so `threads` cannot read git: it holds the request's mark and the agreement's data and words, and the new package `flai/internal/agreement` judges both and says whether an agreement stands.

So code that weighs a thread against a branch goes in a package above both. `flai/domains.yaml` says which way each import may go.

Sources: S-0914, S-1137 (Decisions).
