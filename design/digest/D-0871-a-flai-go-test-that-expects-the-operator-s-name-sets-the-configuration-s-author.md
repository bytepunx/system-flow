---
id: D-0871
title: A flai Go test that expects the operator's name sets the configuration's author itself, since flai otherwise writes the account that runs the test, which passes in each close-out on this host and fails the release workflow on GitHub
kind: cause
sources: [S-1235, I-0642, TH-1857, TH-1853]
topics: [testing, release, ci, flai, go, code]
paths: [flai/cmd/preference_test.go, flai/internal/config/config.go, ".github/workflows/release-flai.yml"]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0871 A flai Go test that expects the operator's name sets the configuration's author itself, since flai otherwise writes the account that runs the test, which passes in each close-out on this host and fails the release workflow on GitHub

`TestPreferenceListsAddsAndStrikes` in `flai/cmd/preference_test.go` expected `by alex: too strict`. With no `author` set, flai takes the name from the operating system account (`currentUser` in `flai/internal/config/config.go`), not from the `USER` variable. So the test passed on this host and in every close-out. GitHub runs it as another account, where the `Go tests` step of `release-flai.yml` failed and nothing after it ran.

Each flai release from 1.141.0 to 1.144.2 got a tag and was never published, and the host stayed on 1.140.0 (I-0642).

S-1235 fixed the test alone: it runs `flai config set author sam` on the test's own configuration and expects `sam`. A later test that checks who did something does the same, with a name that is no account's here.

The delegate decided on TH-1857 to fix the tests in one small story ahead of other flai work, and to repeat no failed run:

> Repeating a failed run cannot help, since each tag holds the same test.

On TH-1853 it decided that the first release after the fix carries every change tagged since 1.140.0, so the older tags are left unpublished.

Sources: S-1235 (`wip/archive/agents/S-1235.md`), I-0642, TH-1857, TH-1853.
