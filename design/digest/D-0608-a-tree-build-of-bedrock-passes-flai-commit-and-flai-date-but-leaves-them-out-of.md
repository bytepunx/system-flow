---
id: D-0608
title: A tree build of bedrock passes FLAI_COMMIT and FLAI_DATE but leaves them out of the image's recipe, since ADR-0295 does not compare a development image's commit and the commit has a label of its own
kind: decision
sources: [S-0740]
topics: [docker, cli, code]
paths: [flai/internal/agentimage/build.go, flai/internal/agentimage/agentimage.go, scripts/agent-image.sh]
date: 2026-11-13
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0760]
---

# D-0608 A tree build of bedrock passes FLAI_COMMIT and FLAI_DATE but leaves them out of the image's recipe, since ADR-0295 does not compare a development image's commit and the commit has a label of its own
