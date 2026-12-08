---
id: D-0526
title: The statsread golden test runs Read with a runner that has no git, since testdata/good sits in this checkout and the real runner would read the monorepo's history into the claims drift
kind: decision
sources: [S-0607, T-2637, S-0608, T-2662]
topics: [server-side, back-end, go]
paths: [flai/internal/statsread/report_test.go, flai/internal/statsread/testdata/good-report.json, flai/internal/metrics/testdata/good, flai/internal/metrics/windows_test.go, flai/internal/metrics/testdata/windows.golden.json]
date: 2026-11-08
status: compacted
absorbed_by: ""
asked_again: []
cited: []
---

# D-0526 The statsread golden test runs Read with a runner that has no git, since testdata/good sits in this checkout and the real runner would read the monorepo's history into the claims drift
