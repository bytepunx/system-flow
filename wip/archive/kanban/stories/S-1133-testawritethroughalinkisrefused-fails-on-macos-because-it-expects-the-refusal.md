---
id: S-1133
type: story
nature: remediation
title: TestAWriteThroughALinkIsRefused fails on macOS, because it expects the refusal to name a path under /etc with nothing after it, and /etc is a link there
status: done
owner: alex
created: 2027-01-01T00:36:29Z
updated: 2027-01-01T01:10:36Z
transitions:
  - to: ready
    at: 2027-01-01T00:47:00Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-01T00:50:48Z
    by: agent-S-1133
  - to: review
    at: 2027-01-01T01:00:57Z
    by: system-flow
  - to: validate
    at: 2027-01-01T01:03:36Z
    by: flai
  - to: done
    at: 2027-01-01T01:10:36Z
    by: orchestrator
tags: [cli, tests]
topics: [testing]
touches: [flai/internal/guard/links_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 632
  priced_by: harness
  turns:
    - day: 2027-01-01
      ceremony: 1
      test_runs: 2
      work: 18
  subagents:
    - type: verifier
      runs: 1
      calls: 4
      cost: 0.1637
      last: 2027-01-01T00:58:00Z
  models:
    - model: claude-opus-5-6
      input: 48
      output: 10279
      cache_read: 5181631
      cache_write: 271101
      cost: 3.4109
    - model: claude-sonnet-5-6
      input: 10
      output: 3997
      cache_read: 121843
      cache_write: 44594
      cost: 0.1637
  strategic:
    - kind: planner
      seconds: 358
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 66
          output: 19144
          cache_read: 7703577
          cache_write: 257949
          cost: 3.9875
    - kind: orchestrator
      seconds: 215
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 49
          output: 409
          cache_read: 1956402
          cache_write: 414303
          cost: 3.0323
        - model: claude-sonnet-5-6
          input: 14
          output: 92
          cache_read: 107312
          cache_write: 83937
          cost: 0.101
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: orchestrator
    at: 2027-01-01T00:43:44Z
  value: 75
  by: planner-S-1133
  at: 2027-01-01T00:44:06Z
forecast:
  duration: 8m
  delivery: 2027-01-01T02:03:00Z
  basis: "Its own forecast of 8m; 2nd in the pull order with an in-progress limit of 2, behind S-1113 and S-1014."
  by: flai
  at: 2027-01-01T00:50:30Z
finalized:
  by: orchestrator
  at: 2027-01-01T00:46:25Z
evidence:
  - criterion: "`TestAWriteThroughALinkIsRefused` passes on Linux, both with the usual temporary folder and with one reached through a link, as macOS reaches it, and no case names a system folder that is a link on macOS or on Linux"
    commit: 4e0646e09cd01b19236c4321281f1930378dc3e8
    files: [flai/internal/guard/links_test.go]
    test: "go test ./internal/guard/ -count=1 passed with the usual temporary folder and with TMPDIR a link; the close-out's go-test tier passed at this head"
    by: agent-S-1133
    at: 2027-01-01T01:00:52Z
  - criterion: The case still holds that a link made to a path that climbs out of the temporary folder is refused, naming where it leads, for the planner and for a read-only sub-agent
    commit: 4e0646e09cd01b19236c4321281f1930378dc3e8
    files: [flai/internal/guard/links_test.go]
    test: "TestAWriteThroughALinkIsRefused: the climbing case to /usr/x is refused for the planner and for the read-only verifier, naming the path"
    by: agent-S-1133
    at: 2027-01-01T01:00:52Z
---
# S-1133 TestAWriteThroughALinkIsRefused fails on macOS, because it expects the refusal to name a path under /etc with nothing after it, and /etc is a link there

## Goal

`TestAWriteThroughALinkIsRefused` in `flai/internal/guard/links_test.go` passes on macOS as it does on Linux, so that it no longer fails the macOS job of the `flai` workflow on GitHub. It failed there for flai 1.136.47 and 1.136.46 on 2026-12-31.

One case of the test fails: `ln -s ../../../../../../../../../etc/x TMP/l`. The guard refuses the command on both systems, which is right. The test then checks the words of the refusal: it expects `this writes TMP/../../../../../../../../../etc/x` followed at once by `, and its role file` for the planner, and by `. Put` for the verifier. On macOS `/etc` is a link to `/private/etc`, so the guard adds `, which leads to /private/etc/x` after the path, as it does for any write through a link, and the words the test looks for are not there. On Linux `/etc` is a folder and nothing is added.

The two failing lines are `links_test.go:117` and `links_test.go:120`. The other cases of the test passed on macOS in those runs.

## Acceptance criteria

- [x] `TestAWriteThroughALinkIsRefused` passes on Linux, both with the usual temporary folder and with one reached through a link, as macOS reaches it, and no case names a system folder that is a link on macOS or on Linux
- [x] The case still holds that a link made to a path that climbs out of the temporary folder is refused, naming where it leads, for the planner and for a read-only sub-agent

## Tasks
- T-4871 The climbing link case of the guard's link test names a folder that is no link on macOS or Linux, and a new case covers a link made to a path that goes through another link

## Notes

Found by the assistant on 2026-12-31 from the log of GitHub run 53058593501, job `test (macos-latest)`, after the operator reported the failed build of flai 1.136.47. Read from the log and the test only: the test was not run on macOS here, as this host is Linux.

Ways to fix it, for the story's agent to choose from: have the case climb to a path that is a folder on both systems rather than `/etc`; or have the test accept the words `, which leads to` and the resolved path after the name when the target's folder is a link. Whether `/var/folders`, where macOS keeps the test's temporary folder, plays a part in other cases was not looked into: those cases passed.

S-1132 fixes the other test that failed in the same runs, `TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed`.

### Planning

Planned in TH-1830. The cause above fits the code: `leads` in `flai/internal/guard/links.go` adds `, which leads to` whenever following a path's links ends elsewhere. The planner ran no test, as `go` is not on its `PATH`, and read no GitHub run, as `gh` is not either.

The solution is the first of the two ways above: the case climbs to `/usr/x`, since `/usr` is a plain folder on macOS and on Linux. The second way would make the test work out its expected words with the code it tests. One new case, `ln -s folder/x TMP/l`, checks those words for a link made to a path behind another link, on both systems.

The touches:

| Touch | Source |
|-------|--------|
| `flai/internal/guard/links_test.go` | Declared; holds the test |

No touch is a folder. `flai touches suggest` lists no other file: one commit, S-1087's, has changed this one. No behaviour of flai changes, so no design or user document does either.

One task, T-4871, holds the whole story: the fix is two lines of one table in one test.

- **Forecast, 8m:** flai's figure, unchanged. The change is smaller than S-1132's, which has 11m from the same median.
- **Cost of delay, 75 USD a week:** flai's figure from the input, unchanged: 30m lost per 168h cycle at 150 USD an hour. The orchestrator set the 30m the planner recommended on TH-1830, the figure the operator set on S-0777 for the same macOS job.
- **No `after`:** the story reads no other open story's output. No other story in progress or in review touches the file.

The first criterion asked for a pass in the macOS job on GitHub, which cannot run before acceptance, since the story's branch is not pushed. The planner reworded it to a run this host can make, as the orchestrator agreed on TH-1830 from D-0475. The macOS job makes the run itself once the story is published. D-0616 and D-0617 say how to stand in for macOS's linked temporary folder on Linux.
- 2027-01-01T01:03:36Z: moved to validate: approved by orchestrator at 2027-01-01T01:02:44Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 4e0646e09cd01b19236c4321281f1930378dc3e8
- Lane: S-1133-20270101T010337Z
- Enqueued verified: 4e0646e09cd01b19236c4321281f1930378dc3e8
- At: 2027-01-01T01:10:36Z

Verdict: pass - both criteria are met at 4e0646e09cd01b19236c4321281f1930378dc3e8
- 1: flai/internal/guard/links_test.go
- 2: flai/internal/guard/links_test.go
