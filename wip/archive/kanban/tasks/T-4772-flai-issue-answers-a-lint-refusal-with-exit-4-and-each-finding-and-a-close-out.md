---
id: T-4772
type: task
nature: remediation
title: flai issue answers a lint refusal with exit 4 and each finding, and a close-out records any finding's words without being refused
status: done
parent: S-1107
owner: alex
created: 2026-12-30T15:24:48Z
updated: 2026-12-31T07:39:48Z
transitions:
  - to: ready
    at: 2026-12-31T07:32:53Z
    by: agent-S-1107
  - to: in-progress
    at: 2026-12-31T07:32:53Z
    by: agent-S-1107
  - to: done
    at: 2026-12-31T07:39:48Z
    by: agent-S-1107
stream: S-1107
tags: [cli, issues, tests]
touches: [flai/cmd/issue.go, flai/cmd/issue_test.go, flai/cmd/check.go, flai/cmd/check_test.go, flai/internal/mcpserver/issues_test.go, docs/users/flai-reference.md, flai/cmd/stream.go, flai/cmd/verify_test.go]
after: [T-4771]
usage:
  source: log
  seconds: 415
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 121
      output: 3787
      cache_read: 429226
      cache_write: 32387
      cost: 0.4212
---
# T-4772 flai issue answers a lint refusal with exit 4 and each finding, and a close-out records any finding's words without being refused

## Work

Waits for T-4771, whose refusal it reports, and which changes `flai/cmd/issue.go` too.

1. In `flai/cmd/issue.go`, make `issue new`, `bump`, and `close` answer an `*mdlint.Error` as `flai stream state` does: exit 4, each finding with its line and rule, and under `--json` a `refused` object with the path, the reason, and the findings. The host API maps exit 4 of `issue.new`, `issue.bump`, and `issue.close` to a refusal already, so the dashboard shows the reason.
2. Say in the help of the three commands that text the project's lint rejects is refused and nothing is written, then generate `docs/users/flai-reference.md` again with `make flai-reference`.
3. In `recordOutside` in `flai/cmd/check.go`, put each finding's message in a code span of its own beside the path. flai composes that text from other files' content, so a message with a bare URL or an unpaired asterisk would otherwise be refused, and every close-out that met it would stop at its record step.
4. Show with tests that the MCP tools `issue_new`, `issue_bump`, and `issue_close` answer the refusal with its rule and line. They need no change of their own.

## Done when

- [ ] A test shows each of the three commands exits 4 on text the lint rejects, prints the rule and the line, and gives them as `refused` under `--json`
- [ ] A test shows a refused call with `--commit`, with `--autocommit`, and with `--upstream` writes no issue, leaves `summary.md` as it was, and commits nothing
- [ ] A test shows `flai check --record-issues` records a finding whose message holds a bare URL, an asterisk pair, and a backtick, that the issue it writes brings no lint finding, and that a second run for the story records it only once
- [ ] A test shows each of the three MCP tools refuses such text, naming the rule and the line, and commits nothing with `commit`
- [ ] `TestReferenceIsCurrent` and the tests of `./cmd` and `./internal/mcpserver` pass under `-short`

## Notes
