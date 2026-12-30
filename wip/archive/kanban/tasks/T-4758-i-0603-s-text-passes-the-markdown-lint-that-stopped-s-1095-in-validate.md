---
id: T-4758
type: task
nature: remediation
title: I-0603's text passes the markdown lint that stopped S-1095 in validate
status: done
parent: S-1095
owner: alex
created: 2026-12-30T14:04:39Z
updated: 2026-12-30T14:05:05Z
transitions:
  - to: ready
    at: 2026-12-30T14:04:49Z
    by: agent-S-1095
  - to: in-progress
    at: 2026-12-30T14:04:49Z
    by: agent-S-1095
  - to: done
    at: 2026-12-30T14:05:05Z
    by: agent-S-1095
stream: S-1095
tags: []
touches: [design/issues/I-0603-flai-s-markdown-lint-reads-a-root-markdownlint-cli2-yaml-with-no-config-key-in.md, design/issues/I-0605-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md]
usage:
  source: log
  seconds: 16
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 41
      output: 1395
      cache_read: 201445
      cache_write: 12906
      cost: 0.1706
    - model: claude-sonnet-5-6
      input: 8
      output: 3708
      cache_read: 204758
      cache_write: 46789
      cost: 0.1745
---
# T-4758 I-0603's text passes the markdown lint that stopped S-1095 in validate

## Work

flai serve's validate job sent S-1095 back on TH-1782: the smoke suite's markdown lint fails on I-0603, which main recorded in b81e6e333. Its instance held bare asterisk patterns, which markdownlint reads as emphasis (MD037). Put them in code spans, and change nothing else in the issue. It is main's fault and not this story's, and a one-line fix, so it is made here (D-0738).

## Done when

- `scripts/lint-md.sh` reports no issue over the whole tree.
- `flai test --suite smoke` passes on the branch.

## Notes
