---
id: D-0459
title: flai serve starts a formula's scheduled instance by running flai formula run --ready --autocommit through os.Executable, since internal/serve cannot import the cmd package that makes the instance
kind: decision
sources: [S-0422, T-1778, T-2012, S-0424]
topics: [cli, go, code, flai]
paths: [flai/internal/serve/formula_schedule.go, flai/cmd/formula.go, flai/internal/serve/mergequeue.go, flai/internal/serve/analysis_schedule.go]
date: 2026-11-02
status: compacted
absorbed_by: ""
asked_again: []
cited: [S-0424, T-1786]
---

# D-0459 flai serve starts a formula's scheduled instance by running flai formula run --ready --autocommit through os.Executable, since internal/serve cannot import the cmd package that makes the instance
