---
id: D-0587
title: "A story that changes the agent layer's Dockerfile does not rebuild the image under its :local tag, which running agents use; it checks the change on the built image with the environment overridden"
kind: decision
sources: [S-0686, S-0740, S-0760, S-0924]
topics: [docker, harness, release]
paths: [flai/images/system-flow/Dockerfile, flai/images/bedrock/Dockerfile, scripts/agent-image.sh, flai/internal/agentimage/build.go, flai/cmd/image.go]
date: 2026-11-11
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0760]
---

# D-0587 A story that changes the agent layer's Dockerfile does not rebuild the image under its :local tag, which running agents use; it checks the change on the built image with the environment overridden
