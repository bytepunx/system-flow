---
id: T-4828
type: task
nature: improvement
title: The kluster pass, its requests, and the checks runs move to a package over the base and the launcher
status: backlog
parent: S-1126
owner: agent
created: 2026-12-31T13:03:26Z
updated: 2026-12-31T13:03:26Z
transitions: []
stream: S-1126
tags: [cli]
touches: [flai/internal/serve/checks.go, flai/internal/serve/checks_config.go, flai/internal/serve/checks_test.go, flai/internal/serve/checks_thread.go, flai/internal/serve/checks_thread_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_awaited.go, flai/internal/serve/kluster_checks.go, flai/internal/serve/kluster_env.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_tried.go, flai/internal/serve/lane.go, flai/internal/serve/resolvejob.go, flai/internal/serve/serve.go, flai/internal/serve/statejob.go, flai/internal/hostmigrate/hostmigrate.go, flai/cmd/checks.go, flai/cmd/serve_checks.go, flai/domains.yaml]
---
# T-4828 The kluster pass, its requests, and the checks runs move to a package over the base and the launcher

## Work

Criteria 1 to 5. It waits for nothing.

Break the cycle first, inside `serve`: names both the kluster and the job files use, such as `carriedActions`, `exitCodeOf`, `lastLines`, and `terminateThenKill`, go to the base. What the pass asks of a job, such as whether the lane or a state job waits for a deploy, is passed in as a function. Then move the files and their tests with `git mv`, export what the jobs, the commands, and `hostmigrate` use, and point them at the package.

Shared test helpers, such as `fakeKluster`, go to the package of test helpers. Add the boundary test in `serve`.

## Done when

- `go list -deps` on the package shows neither `serve` nor a job.
- The narrative holds the count of test functions before and after, equal but for the boundary test.
- The boundary test covers a deploy that passes, one that fails, one that times out, and one cut by `serve`'s own stop, each as the state job that waits on it sees it.
- The tests of `./internal/serve`, the new package, `./internal/hostmigrate`, and `./cmd` pass, those that need real git too.

## Notes
