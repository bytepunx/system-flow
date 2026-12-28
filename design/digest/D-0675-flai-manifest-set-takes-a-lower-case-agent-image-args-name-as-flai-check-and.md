---
id: D-0675
title: flai manifest set takes a lower-case agent.image.args name, as flai check and Docker do, so the command never refuses a build argument the check accepts
kind: decision
sources: [S-0839, T-3574]
topics: [flai, cli, go, docker]
paths: [flai/internal/manifest/settings.go, flai/internal/manifest/agent.go, flai/cmd/manifest.go, docs/operators/settings.md, design/system/project-manifest.md]
date: 2026-11-27
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0675 flai manifest set takes a lower-case agent.image.args name, as flai check and Docker do, so the command never refuses a build argument the check accepts
