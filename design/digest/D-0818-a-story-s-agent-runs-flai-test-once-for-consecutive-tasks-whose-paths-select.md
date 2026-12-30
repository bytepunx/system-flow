---
id: D-0818
title: A story's agent runs flai test once for consecutive tasks whose paths select the same Go packages, after the last of them, and still commits and closes each task alone
kind: decision
sources: [S-1073, S-0599, S-1085]
topics: [testing, go, delegation]
paths: [design/conventions/testing.md, design/conventions/tooling.md]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0818 A story's agent runs flai test once for consecutive tasks whose paths select the same Go packages, after the last of them, and still commits and closes each task alone

Two stories whose agent worked its own tasks in turn found that a second `flai test` would run the packages the first had just run, or was about to. Each ran it once.

S-1073 had two tasks in `flai/internal/serve` and `flai/cmd`, from its Decisions (`wip/archive/agents/S-1073.md`):

```text
One run of the static and behaviour suites covers T-4597 and T-4598: the Go
tier takes seven minutes on one core and runs the same two packages for both.
Each task is still committed and closed alone.
```

S-0599 left out the run after its first task, from its Decisions (`wip/archive/agents/S-0599.md`):

```text
flai test ran once over itemedit and serve after T-2647, not after T-2641 as
well: that run covers itemedit's importers, serve among them, and every tier
passed.
```

It holds for S-1073's case: both tasks change the same packages, so a run after the later one takes in the earlier one's change. It does not hold for tasks whose paths select different packages or tiers.

S-0599's case no longer holds. Its run covered `itemedit` through the importers that the Go tier tested then. Since S-1085 the `go-test` tier tests the changed packages alone, with `-short`, in `flai test` as in the close-out ([ADR-0411](../adrs/0411-this-repository-s-close-out-runs-no-integration-tier-it-runs-the-short-go-tests-of.md)). So the one run is given the paths of every task it covers, not only the last task's.

Sources: S-1073, S-0599, S-1085.
