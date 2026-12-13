---
id: D-0606
title: release-flai.yml's agent-images job downloads the release's flai and pilot archives with gh and checks them against the signed checksums.txt with openssl, rather than taking GoReleaser's dist folder by an artifact action, which would need a new action pin
kind: decision
sources: [S-0734]
topics: [release, ci, docker, security]
paths: [".github/workflows/release-flai.yml", scripts/ci-pins.sh, design/tech/ci.md]
date: 2026-11-13
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0606 release-flai.yml's agent-images job downloads the release's flai and pilot archives with gh and checks them against the signed checksums.txt with openssl, rather than taking GoReleaser's dist folder by an artifact action, which would need a new action pin
