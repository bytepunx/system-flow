---
id: D-0546
title: A sub-agent that moves Go code between files moves it by line ranges and fixes the imports with golangci-lint fmt, since no goimports is installed and the project's golangci config runs goimports as a formatter
kind: decision
sources: [S-0631]
topics: [go, code, delegation]
paths: [flai/.golangci.yaml]
date: 2026-11-10
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0546 A sub-agent that moves Go code between files moves it by line ranges and fixes the imports with golangci-lint fmt, since no goimports is installed and the project's golangci config runs goimports as a formatter
