---
id: D-0611
title: flai serve's checks wait for the image job before their timeout starts, outside flai serve checks timeout, so a long image build does not time the checks out
kind: decision
sources: [S-0751]
topics: [docker, code, go]
paths: [flai/internal/serve/checks.go, flai/internal/serve/imagejob.go]
date: 2026-11-13
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0611 flai serve's checks wait for the image job before their timeout starts, outside flai serve checks timeout, so a long image build does not time the checks out
