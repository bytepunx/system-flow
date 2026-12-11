---
id: D-0596
title: This host's ephemeral port range is 40525 to 44620, only 4096 ports, which every port 0 listener and outgoing connection of concurrent close-outs draws from, so a test or server that frees a port and binds it again by number picks outside that range
kind: decision
sources: [S-0714, T-3114, I-0342]
topics: [testing, go, code]
paths: [flai/internal/components/devserver.go, design/system/component-library.md]
date: 2026-11-11
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0596 This host's ephemeral port range is 40525 to 44620, only 4096 ports, which every port 0 listener and outgoing connection of concurrent close-outs draws from, so a test or server that frees a port and binds it again by number picks outside that range
