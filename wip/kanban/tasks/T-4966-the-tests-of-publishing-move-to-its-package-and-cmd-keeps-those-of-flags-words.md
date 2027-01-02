---
id: T-4966
type: task
nature: improvement
title: The tests of publishing move to its package, and cmd keeps those of flags, words, and exit codes
status: backlog
parent: S-1241
owner: agent
created: 2027-01-02T09:28:04Z
updated: 2027-01-02T09:28:04Z
transitions: []
stream: S-1241
tags: [cli]
touches: [flai/internal/releaserun/releaserun_test.go, flai/internal/releaserun/suites_test.go, flai/cmd/release_behind_test.go, flai/cmd/release_evaluate_test.go, flai/cmd/release_lock_test.go, flai/cmd/release_moved_test.go, flai/cmd/release_pending_test.go, flai/cmd/release_publish_suites_test.go, flai/cmd/release_push_action_test.go, flai/cmd/release_remote_test.go, flai/cmd/push_test.go, flai/domains.yaml]
after: [T-4965]
---
# T-4966 The tests of publishing move to its package, and cmd keeps those of flags, words, and exit codes

## Work

Criteria 3 to 5. It waits for T-4965, since the tests call the package it makes.

Go through the nine test files, 41 test functions. A test of what a publish decides or writes moves and calls the package. A test of a flag, of words printed, of an exit code, or of `--json` stays. A test of both is split. Move the slowest first, since the gain is in the time that leaves `cmd`.

Keep a list in the narrative: each test function, where it went, and, for one that is gone, the test that covers its case.

Two tests already run the command over the boundary, and stay: `TestPushPendingOverADivergedRemoteCarriesTheButtonThatTakesItsCommits` and `TestReleasePendingFailsWhenTheIndexLockStaysHeld`. Add the exit code and the words to them where they lack them, and write the cases of criterion 5 they do not cover.

## Done when

- The list accounts for every test function there was before.
- The moved tests cover the refusals as well as the publish: nothing pending, a remote that moved before the push and during it, a tag that reached the remote already, a suite that fails, one that is stopped, a suite the manifest does not have, an index lock that stays held, and a remote that cannot be reached.
- `cmd` has a test for each exit code `flai release` and `flai push` give.
- The tests of both packages pass, those that need real git too.

## Notes

- **Shared helpers.** `pendingProject` is used by `accept_epic_test.go` and `hostapi_reads_test.go` too, `setReleasePolicy` by `accept_release_due_test.go` and `hostapi_reads_test.go`, and `evaluateProject` by the latter. Keep what they use in `cmd` under the same names, so that those files do not change.
- **Where a helper for both packages goes.** The domain check judges test files too. A package that tests of `delivery` and of `cmd` share must be in `delivery` or below it, such as the one S-1121 makes or `flai/internal/gittest`. `flai/internal/serve/servetest` is above it.
