---
id: D-0663
title: flai release --pending waits out a git index lock another process holds for a moment, as flai accept does, and fails with git's message only when the lock stays held about nine seconds
kind: cause
sources: [I-0359, S-0833]
topics: [release, flai, cli, go, code, git]
paths: [flai/cmd/release.go, flai/cmd/release_lock_test.go, flai/internal/storygit/indexlock.go, docs/users/flai.md, design/issues/I-0359-flai-release-pending-fails-when-another-process-holds-the-main-checkout-s-git.md]
date: 2026-11-17
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0663 flai release --pending waits out a git index lock another process holds for a moment, as flai accept does, and fails with git's message only when the lock stays held about nine seconds
