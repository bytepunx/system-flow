---
id: D-0573
title: scripts/agent-image.sh probes only the credential helper credsStore names, not credHelpers, since the base images come from Docker Hub, which credsStore serves
kind: decision
sources: [S-0713, I-0339]
topics: [docker, harness]
paths: [scripts/agent-image.sh, scripts/agent-image-test.sh, docs/operators/runbooks/agent-container.md]
date: 2026-11-10
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0573 scripts/agent-image.sh probes only the credential helper credsStore names, not credHelpers, since the base images come from Docker Hub, which credsStore serves
