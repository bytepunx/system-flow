---
id: T-4816
type: task
nature: improvement
title: The contract package holds what serve and the commands use of hostapi, and hostapi's handlers import it
status: backlog
parent: S-1120
owner: agent
created: 2026-12-31T13:01:28Z
updated: 2026-12-31T13:32:57Z
transitions: []
stream: S-1120
tags: [cli]
touches: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/writes_run.go, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/images.go, flai/internal/hostapi/components.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/import.go, flai/internal/hostapi/kluster.go, flai/internal/hostapi/kluster_forward.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/run_status.go, flai/internal/hostapi/settings.go, flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_describe_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flai/internal/hostapi/notify_test.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/hostapi_test.go, flai/cmd/serve_actions.go, flai/domains.yaml]
---
# T-4816 The contract package holds what serve and the commands use of hostapi, and hostapi's handlers import it

## Work

Criterion 1. It waits for nothing.

Make the contract package at the path `code-domains.md` names. Move into it the action constants and the questions about them, `Entry`, `Host`, `Request`, `Run`, `Ran`, `Runner`, `Written`, the errors callers compare with, and the job types of `images.go`, `components.go`, and `kluster.go`. List first every name a package outside `hostapi` uses, and let that list decide.

`Host` holds functions and interfaces whose types name other packages. Keep those imports to types, and move no handler.

Leave an alias in `hostapi` for each name, so that `cmd`, `mcpserver`, and `check`, which use the handlers too, need no change. Only `serve` moves to the contract package, in the next task.

## Done when

- The contract package builds without `hostapi`, and `go list -deps` on it shows none of the handlers.
- An error compared with `errors.Is` or `errors.As` across the two packages still matches, which a test shows for `ErrNoAgent`, `ErrNoImages`, and a refusal.
- The tests of `./internal/hostapi` pass, and the count of test functions is unchanged.

## Notes

Added by planner-S-1120 on 2026-12-31, from reading the code. Nothing was compiled.

An alias to a type of another package takes no methods and shows no unexported field. Four of the types that move have one or the other, so the handlers change in more files than the constants alone would need:

- **`Host` has six methods in `hostapi`:** `enabled`, `enabledEverywhere`, `record`, `notifyRun`, `restartLimit`, and `ServeActions`. Make each a function that takes the `Host`. `ServeActions` reads the write tables, so it stays with the handlers. `flai/cmd/serve_actions.go` calls it, so that one call in `cmd` changes.
- **`Requests` has five:** `runBegin`, `runEnd`, `runOf`, `begin`, and `finish`. They too become functions of `hostapi`.
- **`Written.stderr` is unexported,** and the handlers set and read it. Export it and leave it out of the JSON with `json:"-"`, since flai serve keeps `Written` in its records and the dashboard reads it. A test that the JSON is unchanged covers this.
- **`Host.Kluster` is a pointer to `KlusterJobs`,** which runs the jobs and is no contract. Make the field an interface of what the handlers call on it. `askServe` also reads its unexported clock, `now`, so the interface needs a method for that. The handlers compare the field with nil, so never put a nil `*KlusterJobs` in it.

`RoleState` is generic, and Go 1.26 allows a generic alias for it.

Put the package below `flai/internal/hostapi/` if `code-domains.md` leaves the path open. The paths of the `flaiover-flai` tier then select it as they are.
