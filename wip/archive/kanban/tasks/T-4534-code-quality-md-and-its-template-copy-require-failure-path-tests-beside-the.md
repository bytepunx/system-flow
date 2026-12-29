---
id: T-4534
type: task
nature: improvement
title: code-quality.md and its template copy require failure-path tests beside the success path, with S-1032 as the worked example
status: done
parent: S-1065
owner: alex
created: 2026-12-24T17:22:14Z
updated: 2026-12-29T02:19:16Z
transitions:
  - to: ready
    at: 2026-12-29T02:05:58Z
    by: agent-S-1065
  - to: in-progress
    at: 2026-12-29T02:05:58Z
    by: agent-S-1065
  - to: done
    at: 2026-12-29T02:19:16Z
    by: agent-S-1065
stream: S-1065
tags: [conventions, template]
touches: [design/conventions/code-quality.md, template/root/design/conventions/code-quality.md]
usage:
  source: log
  seconds: 798
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 112
      output: 2088
      cache_read: 835767
      cache_write: 30763
      cost: 0.4555
    - model: claude-sonnet-5-6
      input: 20
      output: 6266
      cache_read: 499742
      cache_write: 96322
      cost: 0.3535
---
# T-4534 code-quality.md and its template copy require failure-path tests beside the success path, with S-1032 as the worked example

## Work

Criteria 1 and 4. It waits for nothing and shares no path with the other convention tasks.

- In `design/conventions/code-quality.md` § Rules, next to the bullet on a test that fails without the change, add the failure-path rule. Each behaviour a story adds or changes gets tests for its failure paths as well as its success path. A suite that covers only the passing case does not meet a criterion about that behaviour.
- List the failure paths:
  - an error or a refusal returned
  - a record or file missing
  - a dependency failing or timing out
  - an input out of range
  - work that ends without the result it waits for
- Give S-1032 as the worked example: a followed run that fails must show failed, and a job that ends without writing its record must end the follow.
- Write the same text in `template/root/design/conventions/code-quality.md`.

## Done when

- Both copies say the same, and `flai check --strict` and the markdown lint pass on them.

## Notes

Drafted by planner-E-0045.
