---
id: S-1119
type: story
nature: improvement
title: flai serve's forge pass is a package of its own, over a base package that holds what every pass of serve shares
status: backlog
parent: E-0048
owner: agent
created: 2026-12-31T12:59:37Z
updated: 2026-12-31T13:20:53Z
transitions: []
tags: [cli]
topics: [testing, architecture, forge]
touches: [flai/internal/serve/forge.go, flai/internal/serve/forge_test.go, flai/internal/serve/forgemerge.go, flai/internal/serve/forgemerge_test.go, flai/internal/serve/forgestatus.go, flai/internal/serve/forgestatus_test.go, flai/internal/serve/serve.go, flai/internal/serve/restart.go, flai/internal/serve/flow.go, flai/internal/serve/commit.go, flai/internal/serve/kinds.go, flai/cmd/forge.go, flai/cmd/accept_remote.go, flai/domains.yaml, design/system/code-domains.md, design/system/flai-cli.md]
after: [S-1118]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 18
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 5
          output: 32
          cache_read: 149014
          cache_write: 37685
          cost: 0.239
draft: true
forecast:
  duration: 2h
  delivery: 2027-01-02T15:59:00Z
  basis: "Its own forecast of 2h; 24th in the pull order with an in-progress limit of 1, behind S-1102, S-1096, S-1105, S-1108, S-1113, S-1014, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1117 and S-1118."
  by: flai
  at: 2026-12-31T13:20:53Z
---
# S-1119 flai serve's forge pass is a package of its own, over a base package that holds what every pass of serve shares

## Goal

A story that changes how flai serve pushes, reads, or merges pull requests compiles and tests the forge pass and not all of `serve`. The base package this split makes holds what every other pass of `serve` shares, so the later splits have something to stand on. This is the smallest seam in `serve`, so it is where the way of splitting is proved.

## Acceptance criteria

- [ ] A base package below `serve` holds what its passes share: the state folder, the registry's entry, the refusal, how a repository, git, and docker are opened, and the small helpers for words and threads. It imports neither `serve` nor any pass.
- [ ] The forge pass, its merge requests, and the pull request's kept status are a package of their own that imports the base and not `serve`. `serve` holds only the call that starts the pass.
- [ ] Behaviour is unchanged. Every test function of the moved files still exists and passes, in the package of the code it tests. The narrative holds the count before and after. No flag, message, journal line, or file under `.flai-cache` changes.
- [ ] A test in `serve` covers the new boundary: that serve starts the forge pass with the options it needs, and that a refusal from the pass reaches the journal as before.
- [ ] `flai/domains.yaml` holds both packages, and the domain check passes with no new exception.
- [ ] `code-domains.md` has this split's row in its table of figures: the packages and test time a change to the forge pass selects, before and after, against the target named there. If the target is not met, the operator has decided on a thread whether the split is kept.

## Tasks
- T-4813 The base package holds what serve's passes share
- T-4814 The forge pass, its merge requests, and the kept pull request status move to a package that serve starts
- T-4815 The rule for test files of a split domain, and the figures of the forge split, go into the design

## Notes

- Move, do not rewrite. A fix or a renamed message is another story's.
- The split touches files many stories change. Keep it to one session and land it while no other story that changes `serve` is in progress.

### Planning

Planned on 2026-12-31 by planner-E-0048.

- `after` S-1118: this story adds its two packages to `flai/domains.yaml`, in the form S-1118's check reads, and keeps that check passing.
- Why the forge pass first: by the planner's reading of the names each file uses, 15 names of the rest of `serve` are used by the three forge files, and 15 of theirs elsewhere, the fewest of any part. It is 1,950 lines with 34 tests. S-1117's seams replace this reading where they differ.
- Most names that cross are helpers defined in `forge.go` and `forgestatus.go`, such as `mainCheckout`, `short`, `codeSpan`, and `link`. They belong in the base.
- 31 methods on `Dir` stand in files outside `serve.go` and its neighbours. A Go method must be in its type's package, so each becomes a function of the part that owns it, or moves to the base.
- Touches: the forge files and the files that define the shared types are design and layout. `flai/cmd/forge.go` and `flai/cmd/accept_remote.go` use `serve.NewForge`, `serve.MergeStory`, and `serve.ForgeToken`. The new packages' folders do not exist yet and S-1117 may name them otherwise, so they are not claimed.
- Forecast 2h, against the 47m `flai forecast` gives from the touches and the criteria. It is the first split and sets the way for the others, and 31 methods on Dir must move or become functions.
- Delivery 2027-01-02T14:22:00Z is the playout's, moved by that difference. It counts the stories ahead at an in-progress limit of 1, and no wait for a finalized draft or an answer.
- Cost of delay: no value yet. `flai cod` refuses while E-0048 has no input. TH-1802 recommends `time_lost_per_cycle: 8h` on the epic.
