---
id: T-4965
type: task
nature: improvement
title: The logic of publishing a release moves from cmd to a package that the commands call
status: backlog
parent: S-1241
owner: agent
created: 2027-01-02T09:27:50Z
updated: 2027-01-02T10:18:18Z
transitions: []
stream: S-1241
tags: [cli]
touches: [flai/internal/releaserun/releaserun.go, flai/internal/releaserun/suites.go, flai/cmd/release.go, flai/cmd/release_publish_suites.go, flai/cmd/push.go, flai/cmd/release_behind_test.go, flai/cmd/release_evaluate_test.go, flai/cmd/release_moved_test.go, flai/cmd/release_pending_test.go, flai/cmd/release_publish_suites_test.go, flai/cmd/push_test.go, flai/internal/serve/operator_text_test.go, flai/domains.yaml, system-flow.yaml, flai/internal/verify/select_test.go]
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
- **The `operator-text` tier has to select the new package,** or a later change to it alone skips that guard before review, with nothing failing. Add `flai/internal/releaserun/*.go` to the tier's paths in `system-flow.yaml`, and `flai/internal/releaserun/releaserun.go` to the files that must select it in `flai/internal/verify/select_test.go`. T-4818 of S-1121 does the same for its package.

Added on 2027-01-02 by planner-S-1241, which read the three files at the commit of flai 1.144.3:

- **Give the type of a refusal a name with `Refus` in it,** such as `Refusal`. Outside `cmd`'s own `exitError`, the operator text guard knows a refusal by its type's name alone. One of another name is not read, and nothing fails. Attach its buttons with `actions.WithActions`, since `withActions` is `cmd`'s own.
- **The result of each publish suite is printed as that suite ends,** while the next one runs. Pass in a function the package calls with each result. Returned all at once at the end, the same words would come minutes late, and no test would show it.
- **Only the publish suites catch an interrupt.** `runPublishSuites` takes over Ctrl-C and SIGTERM for as long as they run. During the commit, the tags, and the push, an interrupt ends flai at once. Keep that range as it is when the signal handling moves.
- **Some refusals come with a result.** With `--json`, a remote that moved during the push prints the result and exits 3, and a failed suite prints it and exits 5. A push that failed for another reason prints it and exits 0, while in text it exits 1. Return the data and the refusal together, so that `cmd` can keep this.
- **Hand the package the runner `app` has, not a wrapper around it.** S-1240 lets a test's runner do the waits for a held index lock itself, which `RunPastIndexLock` sees from the runner's type. Behind a wrapper the test waits 9 s again.
- **`exitReleaseSuiteFailed` stays in `cmd` under its name.** `flai/cmd/suites_e2e_test.go` uses it. That test needs real git, so the close-out does not run it.
