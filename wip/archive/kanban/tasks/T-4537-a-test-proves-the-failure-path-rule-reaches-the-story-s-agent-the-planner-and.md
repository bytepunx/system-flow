---
id: T-4537
type: task
nature: improvement
title: A test proves the failure-path rule reaches the story's agent, the planner, and the verifier in their prime packs, and the template's changelog names it
status: done
parent: S-1065
owner: alex
created: 2026-12-24T17:22:31Z
updated: 2026-12-29T02:27:24Z
transitions:
  - to: ready
    at: 2026-12-29T02:19:53Z
    by: agent-S-1065
  - to: in-progress
    at: 2026-12-29T02:19:53Z
    by: agent-S-1065
  - to: done
    at: 2026-12-29T02:27:24Z
    by: agent-S-1065
stream: S-1065
tags: [cli, template]
touches: [flai/internal/mcpserver/prime_test.go, template/CHANGELOG.md]
after: [T-4534, T-4535, T-4536]
usage:
  source: log
  seconds: 451
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 286
      output: 5358
      cache_read: 2144066
      cache_write: 78918
      cost: 1.1685
---
# T-4537 A test proves the failure-path rule reaches the story's agent, the planner, and the verifier in their prime packs, and the template's changelog names it

## Work

Criterion 5. It waits for T-4534, T-4535, and T-4536, whose text it looks for.

- Beside `TestPrimeOnThisRepository` in `flai/internal/mcpserver/prime_test.go`, prime this repository three ways: for a story, with role `plan`, and with role `verify`. Find the failure-path rule in each pack: from `code-quality.md` for the story's agent and the verifier, and from `strategic-agents.md` § As the planner for the planner.
- Add one line to `template/CHANGELOG.md` for the three convention changes and the planner's role file.

## Done when

- The test passes on this repository. It fails when the rule's sentence is taken out of any of the three places it reads.
- `flai test` on the changed paths passes. The test runs in the integration tier, as `TestPrimeOnThisRepository` does.

## Notes

Drafted by planner-E-0045.
