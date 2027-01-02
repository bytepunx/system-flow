---
id: D-0616
title: "A flai test that compares a fake script's $(pwd) with a temp path resolves the fixture's temp root with filepath.EvalSymlinks, since macOS's temp dir is a symlink that $(pwd) prints resolved, and a TMPDIR that is a symlink reproduces it on Linux"
kind: decision
sources: [S-0777, S-0928, S-1133, S-1235, I-0642]
topics: [flai, cli, go, code, testing, ci]
paths: [flai/cmd/kluster_test.go, flai/internal/kluster/deploy_test.go, flai/internal/kluster/kluster_test.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/storygit/mounts_test.go, flai/internal/guard/links_test.go, flai/cmd/guard_roles_test.go]
date: 2026-11-13
status: active
absorbed_by: ""
asked_again: []
cited: [S-0928, S-1133, T-4871, TH-1830]
---

# D-0616 A flai test that compares a fake script's $(pwd) with a temp path resolves the fixture's temp root with filepath.EvalSymlinks, since macOS's temp dir is a symlink that $(pwd) prints resolved, and a TMPDIR that is a symlink reproduces it on Linux

S-0777 fixed eight kluster tests that failed on the flai workflow's macOS job. Each compared a fake script's `$(pwd)` with a path under `t.TempDir()`. On macOS the temp dir is under `/var`, a symlink to `/private/var`: `t.TempDir` names the link and `$(pwd)` prints the resolved folder. The comparison failed on the path's spelling alone. D-0077 recorded the same cause for three earlier tests (I-0045).

The decision, from S-0777's Decisions (`wip/archive/agents/S-0777.md`):

```text
Fix in the tests only: resolve each fixture's temp root with filepath.EvalSymlinks, as agentimage/command_test.go and serve/plan_test.go do; flai's behaviour does not change, so no design or user docs change.
```

How it was verified without a macOS host, since the story's branch is not pushed before acceptance and the `test (macos-latest)` job cannot run on it:

```text
On Linux a TMPDIR that is a symlink to a real folder reproduces macOS's /var to /private/var link ... Before the fix: go test -run on the eight tests with TMPDIR a symlink failed all eight ... After the fix: the eight pass, and the whole short suite from flai/ (go test -short -count=1 -skip '^TestGateway' ./...) passes with 0 failures with TMPDIR a symlink.
```

A later test that compares a path a fake or a child process prints with a temp path resolves the temp root first. A story that fixes a macOS-only path failure reproduces it here with a symlinked TMPDIR, kept outside any git repository (see the entry on where that TMPDIR lives), and words its criteria to that run as D-0475 says.

S-0928 met the same cause in paths git prints, not a fake script's: git names a worktree and its registration by the resolved path. It fixed `flai/internal/mcpserver/orchestrate_test.go` and `flai/internal/storygit/mounts_test.go`. Its Decisions (`wip/archive/agents/S-0928.md`) resolve less than S-0777 did:

```text
The macOS fix resolves the path in the test's comparison only, and leaves the fixture's root the unresolved one, so the code under test still runs on a symlinked path (D-0616).
```

That matters, since with `TMPDIR` a symlink two of the tests that failed had found a real fault in the code (D-0745). So resolve the path in the comparison, and ask first whether the code or the test is wrong.

Run the integration tests under the symlinked `TMPDIR` too, not the short suite alone. CI's macOS job stops at its behavior tests, so it hides what fails after them:

```text
T-3949 was added after the plan: with `TMPDIR` a symlink, three integration tests failed that CI's macOS job never reaches, since its behavior tests fail first.
```

S-1133 met a third form of it: a test that names a fixed system path. A case of `TestAWriteThroughALinkIsRefused` (`flai/internal/guard/links_test.go`) climbed out of the temp folder to `/etc/x` and expected the refusal to name that path with nothing after it. On macOS `/etc` is a link to `/private/etc`, so the guard rightly added where it leads, and only the test was wrong. From its Decisions (`wip/archive/agents/S-1133.md`):

```text
The climbing case names `/usr/x`, as the planner proposed, rather than accepting either wording, which would work out the expected words with the code under test.
```

So a test that needs a system folder that is no link names `/usr`, never `/etc`. On Linux, `/dev/fd` is a link that shows the same failure before the fix.

S-1235 met it in a test of `flai guard`, `TestGuardHoldsTheDelegateToTheMainCheckoutsFile` in `flai/cmd/guard_roles_test.go` (I-0642). Git names the project by its resolved folder, and the guard compares paths as text. The test now resolves its project's root with `filepath.EvalSymlinks`. With `TMPDIR` a symbolic link it failed on Linux too before the fix. It was not run on macOS itself (`wip/archive/agents/S-1235.md`, Decisions).

Sources: S-1235 (wip/archive/agents/S-1235.md, Decisions); I-0642, S-0777 (wip/archive/agents/S-0777.md, Decisions); S-0928 (wip/archive/agents/S-0928.md, Decisions); S-1133 (wip/archive/agents/S-1133.md, Decisions).
