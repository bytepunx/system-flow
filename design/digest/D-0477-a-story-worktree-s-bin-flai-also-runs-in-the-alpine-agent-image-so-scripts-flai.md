---
id: D-0477
title: "A story worktree's bin/flai also runs in the Alpine agent image, so scripts/flai-build.sh builds it with CGO_ENABLED=0, scripts/env.sh keeps tool caches in the home when .flai-cache is not writable, and the layer sets GOFLAGS=-buildvcs=false"
kind: decision
sources: [S-0510, I-0255, S-0520, S-0686, S-0724, I-0348, S-0706, I-0259]
topics: [docker, harness, go, code, flaiover]
paths: [scripts/flai-build.sh, scripts/env.sh, flai/images/system-flow/Dockerfile, scripts/flai.sh, scripts/agent-container.sh, scripts/agent-vcs-test.sh, scripts/flai-build-stamp-test.sh, design/system/release-signing.md, flaiover/pnpm-workspace.yaml]
date: 2026-11-03
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0724]
---

# D-0477 A story worktree's bin/flai also runs in the Alpine agent image, so scripts/flai-build.sh builds it with CGO_ENABLED=0, scripts/env.sh keeps tool caches in the home when .flai-cache is not writable, and the layer sets GOFLAGS=-buildvcs=false
