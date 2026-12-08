---
id: T-3742
type: task
nature: remediation
title: Keep a checks run's state, cancel file, and log under its project's .flai-cache
status: done
parent: S-0884
owner: alex
created: 2026-12-08T03:15:35Z
updated: 2026-12-08T03:56:35Z
transitions:
  - to: ready
    at: 2026-12-08T03:44:26Z
    by: agent-S-0884
  - to: in-progress
    at: 2026-12-08T03:44:27Z
    by: agent-S-0884
  - to: done
    at: 2026-12-08T03:56:35Z
    by: agent-S-0884
stream: S-0884
tags: [flai]
touches: [flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_requests_test.go]
usage:
  source: log
  seconds: 728
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 85
      output: 23049
      cache_read: 5364413
      cache_write: 206202
      cost: 2.8113
---
# T-3742 Keep a checks run's state, cancel file, and log under its project's .flai-cache

## Work

- In `flai/internal/serve/checks.go`, key a run by its project's root and story: state, cancel file, and log under `<root>/.flai-cache/checks/` (`<story>.json`, `<story>.cancel`, `<story>-<time>.log`), in place of `Dir.checksState`, `checksCancel`, and the log path under the host's serve folder. `RunChecksAs`, `ChecksState`, and `CancelChecks` take the root; the refusal of a second run is per project and story.
- In `flai/internal/serve/kluster.go`, make `runChecks` pass the root, so the namespace record's `checks_log` names the log kept under the project.
- Add a test to `flai/internal/serve/checks_test.go` with two projects that each have a story `S-0007`: both run at once, each state and log is its own, and a cancel in one stops only its own run. Bring the checks tests in `kluster_test.go` and `statejob_test.go` onto the new place.
- Write nothing under `~/.flai/serve/checks/`; leave what is there.

Waits for nothing: it is the first layer.

## Done when

- A run's state, cancel file, and log are under its project's `.flai-cache/checks/`, and nothing is written under the host's serve folder.
- The two-project test passes, and `flai test` passes on the changed paths.

## Notes
