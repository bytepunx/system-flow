---
id: S-1133
type: story
nature: remediation
title: TestAWriteThroughALinkIsRefused fails on macOS, because it expects the refusal to name a path under /etc with nothing after it, and /etc is a link there
status: backlog
owner: alex
created: 2027-01-01T00:36:29Z
updated: 2027-01-01T00:36:29Z
transitions: []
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
draft: true
---
# S-1133 TestAWriteThroughALinkIsRefused fails on macOS, because it expects the refusal to name a path under /etc with nothing after it, and /etc is a link there

## Goal

`TestAWriteThroughALinkIsRefused` in `flai/internal/guard/links_test.go` passes on macOS as it does on Linux, so that it no longer fails the macOS job of the `flai` workflow on GitHub. It failed there for flai 1.136.47 and 1.136.46 on 2026-12-31.

One case of the test fails: `ln -s ../../../../../../../../../etc/x TMP/l`. The guard refuses the command on both systems, which is right. The test then checks the words of the refusal: it expects `this writes TMP/../../../../../../../../../etc/x` followed at once by `, and its role file` for the planner, and by `. Put` for the verifier. On macOS `/etc` is a link to `/private/etc`, so the guard adds `, which leads to /private/etc/x` after the path, as it does for any write through a link, and the words the test looks for are not there. On Linux `/etc` is a folder and nothing is added.

The two failing lines are `links_test.go:117` and `links_test.go:120`. The other cases of the test passed on macOS in those runs.

## Acceptance criteria

- [ ] `TestAWriteThroughALinkIsRefused` passes in the macOS job of the `flai` workflow on GitHub, and still passes on Linux
- [ ] The case still holds that a link made to a path that climbs out of the temporary folder is refused, naming where it leads, for the planner and for a read-only sub-agent

## Tasks

## Notes

Found by the assistant on 2026-12-31 from the log of GitHub run 53058593501, job `test (macos-latest)`, after the operator reported the failed build of flai 1.136.47. Read from the log and the test only: the test was not run on macOS here, as this host is Linux.

Ways to fix it, for the story's agent to choose from: have the case climb to a path that is a folder on both systems rather than `/etc`; or have the test accept the words `, which leads to` and the resolved path after the name when the target's folder is a link. Whether `/var/folders`, where macOS keeps the test's temporary folder, plays a part in other cases was not looked into: those cases passed.

S-1132 fixes the other test that failed in the same runs, `TestARecommendationIsNotAnAnswerWhenNoOwnerIsNamed`.
