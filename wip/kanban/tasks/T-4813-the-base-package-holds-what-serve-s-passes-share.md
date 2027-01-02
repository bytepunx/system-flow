---
id: T-4813
type: task
nature: improvement
title: The base package holds what serve's passes share
status: backlog
parent: S-1119
owner: agent
created: 2026-12-31T13:01:08Z
updated: 2027-01-02T10:11:37Z
transitions: []
stream: S-1119
tags: [cli]
touches: [flai/internal/serve/base.go, flai/internal/serve/serve.go, flai/internal/serve/serve_test.go, flai/internal/serve/projects.go, flai/internal/serve/projects_test.go, flai/internal/serve/restart.go, flai/internal/serve/flow.go, flai/internal/serve/flow_test.go, flai/internal/serve/commit.go, flai/internal/serve/kinds.go, flai/internal/serve/kinds_test.go, flai/internal/serve/forge.go, flai/internal/serve/forgestatus.go, flai/internal/serve/kluster.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/candidates.go, flai/domains.yaml, flai/internal/serve/base/base.go, flai/internal/serve/base/base_test.go]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 19
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 2
          output: 13
          cache_read: 104228
          cache_write: 2859
          cost: 0.1376
---
# T-4813 The base package holds what serve's passes share

## Work

Criterion 1. It waits for nothing.

Make the package at the path `code-domains.md` names for the base. Move into it `Dir` and `Entry`, `Refused` and `refused`, `openRepo`, `gitOf`, and `dockerOf`, the commit helper, the readings of a state's kind, and the helpers `mainCheckout`, `short`, `codeSpan`, `link`, and `count`. Export what the passes use. The base's `Dir` has what is general: its paths, the write, the lock, and the registry. `serve` keeps its own `Dir` over it, with the 63 methods declared outside `serve.go` where they are.

`gitOf`, `dockerOf`, and `openRepo` take the whole `Options` today. Give the base only the fields they read, so that it does not import what `Options` names.

Move files with `git mv` where a file moves whole, so that history and other branches' rebases follow it. Add the package to `flai/domains.yaml`.

## Done when

- `serve` builds on the base, and the base imports neither `serve` nor `hostapi`'s handlers.
- The base's own tests moved with their code. They cover a folder that is missing, a state file that does not parse, and a repository that cannot be opened.
- The tests of `./internal/serve`, `./cmd`, and `./internal/mcpserver` pass, those that need real git too.

## Notes

Added by planner-S-1119 on 2026-12-31. The sentences on `Dir` in the Work were changed as TH-1806 approved.

- **How `serve` stays small to change.** Put what `serve` keeps over the base in one new file, `base.go`: its `Dir`, the types it takes from the base under their old names, and the wrappers that pass the fields of `Options` on. The other files of `serve` then need no edit, and other stories' branches rebase over this one.
- **`projects.go` holds two parts of the registry.** `Entry.Unavailable` must move with its type, and `Register` calls `keyTaken`. `Unavailable` reads the manifest alone, so its callers in `serve.go` and `flai/cmd/serve.go` stay as they are.
- **`commit.go` holds no commit helper.** Its one function, `Commit`, starts a story's agent, so it stays in `serve`.
- **`kinds.go` does not move whole.** `launcher.open` stays with the launcher.
- **Helpers the forge pass needs from other files:** `withActions` and its error type in `orchestrate_hold.go`, `carriedActions` in `kluster.go`, and `exists` in `candidates.go`. Also `forgeAuthor`, `openThread`, and `sendBackBy`, which the forge files define and other passes use.
- **`openRepo` keeps a memory.** `refusedFlows` holds what was last logged for each project, so that a broken workflow file is told once. Keep one of it for all passes.

Added by planner-E-0048 on 2027-01-02:

- **The path is `flai/internal/serve/base`,** in the domain `serve`, as `code-domains.md` says. The `serve` domain may import `hostapi`, so the check does not keep the base from importing its handlers. Show that it does not with `go list -deps`.

Added by planner-S-1119 on 2027-01-02, from reading the code. Nothing was compiled:

- **Keep the wrappers in `serve` functions, under their old names.** The operator text guard in `operator_text_test.go` reads one package at a time and knows a helper by its declaration there. It takes the text of a call as a refusal when the function's name says so, as `refused` does, and as settled when the function has a parameter of actions, as `withActions` does. So write `func refused(format string, args ...any) error` and `func withActions(err error, acts ...actions.Action) error`, each one line over the base. With `var refused = base.NewRefused` the guard would stop reading `serve`'s refusals, and nothing would fail.
