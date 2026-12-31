---
id: T-4828
type: task
nature: improvement
title: The kluster pass, its requests, and the checks runs move to a package over the base and the launcher
status: backlog
parent: S-1126
owner: agent
created: 2026-12-31T13:03:26Z
updated: 2026-12-31T14:47:11Z
transitions: []
stream: S-1126
tags: [cli]
touches: [flai/internal/serve/checks.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_awaited.go, flai/internal/serve/kluster_checks.go, flai/internal/serve/kluster_env.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_tried.go, flai/internal/serve/serve.go, flai/internal/serve/statejob.go, flai/cmd/checks.go, flai/cmd/serve_checks.go, flai/domains.yaml, flai/internal/serve/base.go, flai/internal/serve/base_test.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/launcher_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go, flai/cmd/checks_test.go, flai/cmd/import_commit.go, flai/cmd/serve_actions_test.go, flai/cmd/serve_agent.go, flai/cmd/serve_view.go]
after: [T-4853]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 26
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 4
          output: 38
          cache_read: 229330
          cache_write: 28864
          cost: 0.3314
---
# T-4828 The kluster pass, its requests, and the checks runs move to a package over the base and the launcher

## Work

Criteria 1 to 5. It waits for T-4853, which cuts what crosses, so that this is a move.

Move the files and their tests with `git mv`, export what the jobs and the commands use, and point them at the package.

Shared test helpers, such as `fakeKluster`, go to the package of test helpers. Add the boundary test in `serve`.

## Done when

- `go list -deps` on the package shows neither `serve` nor a job.
- The narrative holds the count of test functions before and after, equal but for the boundary test.
- The boundary test covers a deploy that passes, one that fails, one that times out, and one cut by `serve`'s own stop, each as the state job that waits on it sees it.
- The tests of `./internal/serve`, the new package, `./internal/hostmigrate`, and `./cmd` pass, those that need real git too.

## Notes

Added by planner-S-1126 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled. The first two paragraphs of the Work were changed as TH-1815 approved.

- **What the jobs use of the pass:** `klusterSkip`, `readKlusterTried`, `checksFailureTitle`, and `klusterFailureTitle`, all in `statejob.go`. `serve` uses `newKlusterPass`, `KlusterRunner`, `ChecksConfig`, and the checks thread's function. Whether a state job waits on a deploy needs nothing passed in: the pass reads the job's file through `closeout.ReadStateJob`.
- **The commands.** Five files of `flai/cmd` name the checks: `checks.go`, `serve_checks.go`, `import_commit.go`, `serve_agent.go`, and `serve_view.go`, with two test files. Point them at the package, with no alias in `serve`.
- **The operator text guard.** `operator_text_test.go` parses the folders its `opScanned` lists, and would pass over text that leaves `flai/internal/serve` with nothing failing. Add the new package, and rename four entries of `notForTheOperator`: `checksFailureText`, `klusterFailureText`, `heldText`, and `klusterPass.answerReview`.
- **Which helpers can be shared.** `fakeKluster`, `klusterBlock`, `klusterActSame`, and `writeFakeRecord` need only `flai/internal/kluster` and `actions`. `nsCheck` and `waitForRunning` name types of the package that moves. A helper package that imports it cannot serve its own tests, because Go refuses the cycle, so each side keeps its own copy.
- **Log lines keep `component: serve`,** and no file under `.flai-cache` or flai serve's state folder changes its name.
- **The count to compare.** The four test files hold 133 of the 1,236 test functions `serve` had on 2026-12-31. Count again at the start.
