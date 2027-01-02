---
id: T-4965
type: task
nature: improvement
title: The logic of publishing a release moves from cmd to a package that the commands call
status: backlog
parent: S-1241
owner: agent
created: 2027-01-02T09:27:50Z
updated: 2027-01-02T09:28:49Z
transitions: []
stream: S-1241
tags: [cli]
touches: [flai/internal/releaserun/releaserun.go, flai/internal/releaserun/suites.go, flai/cmd/release.go, flai/cmd/release_publish_suites.go, flai/cmd/push.go, flai/cmd/release_behind_test.go, flai/cmd/release_evaluate_test.go, flai/cmd/release_moved_test.go, flai/cmd/release_pending_test.go, flai/cmd/release_publish_suites_test.go, flai/cmd/push_test.go, flai/internal/serve/operator_text_test.go, flai/domains.yaml]
---
# T-4965 The logic of publishing a release moves from cmd to a package that the commands call

## Work

Criteria 1, 2, and 6. It waits for nothing in this story.

Make `flai/internal/releaserun` and move into it what `release.go`, `release_publish_suites.go`, and `push.go` decide or write. 21 functions there are methods on `app`. Give the package a value of its own with what they read of it: git, the configuration, the clock, and a logger. Follow the section S-1121 wrote in `code-domains.md` on what an entry point keeps.

The package returns what happened as data, with typed refusals that carry their own words and actions. `cmd` prints the outcome, and gives the exit codes and `--json`.

`delivery` may import neither `hostapi` nor `agents`, where `guard` is. So these are passed in, or stay in `cmd`:

- **Whether an agent flai serve started may publish.** `servedPublishHeld` reads `guard.StartedByEnv`, `guard.StartedByServe`, and the `push` host action. It is a question to the caller, so it may stay in `cmd` and run before the package is called.
- **Whether the template's own release is published too.** `push.go` reads the `auto-publish` host action, and `app.publishTemplate` in `template.go` does the work. Pass in one function.

## Done when

- `go list -deps` on the package shows neither Cobra, `cmd`, `hostapi`, nor `guard`, and the domain check passes with no new exception.
- The tests of `cmd` pass, those that need real git too. They are the proof that behaviour is unchanged. Only calls of functions that moved change, and no assertion.
- The package adds the same lines to the log as before, under the same component.

## Notes

- **The helpers it uses of `cmd`:** `firstLine`, `short`, `mainRootOf`, and `tagsNote` are small. S-1121 may have moved the first. Put each where both sides may import it, or keep a copy when it is one line.
- **The operator text guard.** `flai/internal/serve/operator_text_test.go` reads the folders its `opScanned` lists, `flai/cmd` among them. Text that leaves the folder leaves the guard with nothing failing. Add the new package.
- **`flai release` does more than publish.** It also plans the release of one item. Move that planning too, and leave the printing of a plan in `cmd`.
- **What `--json` prints has a second reader.** The host API runs `flai release --pending` for the Publish of the dashboard, in `flai/internal/hostapi/writes_outcome.go`.
