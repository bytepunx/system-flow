---
id: D-0814
title: A flai record whose loss could have a write done twice takes its turn with filelock.Lock alone and refuses when no turn comes, not with serve's lockFile, which goes on without the lock, nor behind a mutex, which has no time limit
kind: decision
sources: [S-1079, I-0539]
topics: [flai, go, code]
paths: [flai/internal/serve/requests.go, flai/internal/serve/restart.go, flai/internal/filelock/filelock.go]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0814 A flai record whose loss could have a write done twice takes its turn with filelock.Lock alone and refuses when no turn comes, not with serve's lockFile, which goes on without the lock, nor behind a mutex, which has no time limit

S-1079 made flai's processes take turns at `serve/requests.json`, the records that keep a repeated host write from being done twice. Its narrative (`wip/archive/agents/S-1079.md`, Decisions) records two choices:

- "`Requests` waits ten seconds for its turn, then refuses without calling `change`: `lockFile`, which goes on without the lock, would let a write run unrecorded."
- "`requestsMu` is removed after the review: `filelock` already keeps goroutines of one process apart, and a mutex taken before it has no time limit, so callers queued behind a stuck holder would have waited ten seconds each in turn."

`lockFile` in `flai/internal/serve/restart.go` waits five seconds and then writes without the lock. That suits state that only advises the dashboard, where a lost race costs one run's record. A record that a refusal rests on calls `filelock.Lock` itself and returns its error.

`budget.json` still takes a mutex, `budgetMu`, before its `lockFile`; S-1079 left it as it was. D-0709 is the case of a state file that needs no lock.

Sources: S-1079, I-0539.
