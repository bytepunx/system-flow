---
id: D-0607
title: "flai image ensure pulls only the harness image the agents run, claude-code, never bedrock, whose layers the harness image carries; the build builds bedrock, then claude-code over it"
kind: decision
sources: [S-0740]
topics: [docker, cli, release]
paths: [flai/internal/agentimage/pull.go, flai/internal/agentimage/ensure.go, flai/internal/agentimage/build.go, design/system/flai-cli.md]
date: 2026-11-13
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0607 flai image ensure pulls only the harness image the agents run, claude-code, never bedrock, whose layers the harness image carries; the build builds bedrock, then claude-code over it
