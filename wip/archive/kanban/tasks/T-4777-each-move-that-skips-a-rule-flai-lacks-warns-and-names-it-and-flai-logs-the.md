---
id: T-4777
type: task
nature: improvement
title: Each move that skips a rule flai lacks warns and names it, and flai logs the board's unknown rules once per process
status: done
parent: S-1109
owner: alex
created: 2026-12-30T15:31:54Z
updated: 2026-12-31T10:44:55Z
transitions:
  - to: ready
    at: 2026-12-31T10:37:51Z
    by: agent-S-1109
  - to: in-progress
    at: 2026-12-31T10:37:52Z
    by: agent-S-1109
  - to: done
    at: 2026-12-31T10:44:54Z
    by: agent-S-1109
stream: S-1109
tags: [cli, tests]
touches: [flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/repo.go, flai/internal/workitem/repo_flow_test.go, flai/cmd/accept.go, flai/cmd/accept_epic_test.go, flai/internal/mcpserver/workflow_test.go, flai/internal/workitem/transition.go, flai/internal/workitem/unknown.go]
after: [T-4776]
usage:
  source: log
  seconds: 422
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 110
      output: 4210
      cache_read: 759938
      cache_write: 48242
      cost: 0.6226
---
# T-4777 Each move that skips a rule flai lacks warns and names it, and flai logs the board's unknown rules once per process

## Work

Waits for T-4776, whose field on a transition holds the rules flai lacks.

1. In `Repo.Move`, `flai/internal/workitem/rules.go`, add one warning for each unknown rule of the transition taken: it was not checked, this flai does not implement it, and upgrading flai or correcting the name clears it. Give the warning whatever severity the board sets, and only once the move is made. `flai move`, the MCP tool `item_move`, and the dashboard already show a move's warnings.
2. Where `flowFile.read` in `repo.go` loads the board, log its unknown rules at warn level, once per process for each file and set of rules, as `WarnUnknown` does for a work item's fields. `flai serve` and the MCP server open the project often, and must not repeat it.
3. Test the issue's own case in `server_test.go`: a project whose board gains a rule this flai lacks, while the MCP server is running, is still served.

## Done when

- [ ] A test shows a move by a transition naming an unknown rule is made and warns naming the rule, with the entry's severity unset, `warn`, and `refuse`
- [ ] A test shows a known rule on the same transition still refuses the move, which then changes nothing
- [ ] A test shows a move by a transition with no unknown rule gives no such warning, though another transition of the board has one
- [ ] A test shows `Open` and `ReloadFlow` accept the board, `FlowErr` is nil, and the log line comes once over repeated opens and again for a different set of rules
- [ ] A test shows an MCP tool call is answered after the board gains an unknown rule, and is still refused once the board has no pull
- [ ] The tests of `./internal/workitem` and `./internal/mcpserver` pass under `-short`

## Notes
