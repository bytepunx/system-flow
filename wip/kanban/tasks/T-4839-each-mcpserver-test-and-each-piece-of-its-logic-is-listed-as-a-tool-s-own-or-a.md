---
id: T-4839
type: task
nature: improvement
title: Each mcpserver test and each piece of its logic is listed as a tool's own or a domain's
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:57Z
updated: 2026-12-31T14:37:57Z
transitions: []
stream: S-1125
tags: [cli]
touches: [design/system/code-domains.md]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 13
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 3
          output: 22
          cache_read: 108141
          cache_write: 27986
          cost: 0.1747
---
# T-4839 Each mcpserver test and each piece of its logic is listed as a tool's own or a domain's

## Work

Criterion 1, and the list for criterion 2. It waits for nothing.

Read the source of `mcpserver` and list in its section of `code-domains.md` the logic that is more than reading a tool's input, calling a domain, and shaping its answer, each with where it should go or why it stays. Hand the wide reading to the explorer.

List each test file in the narrative with its time, what it checks, and what should become of it: stay, move, or be shortened, with the test of the domain that covers the case today where there is one. Take the longest first, and stop where what is left takes under a tenth of the package's time.

If the list shows that nothing worth a change is there, open a thread on this story that recommends keeping only criterion 4, and end as for any question.

## Done when

- The section and the list are written, and each entry names a file.
- `flai check --strict` and the markdown lint pass.

## Notes

What planner-S-1125 found on 2026-12-31, for this task to check and complete. Paths are under `flai/internal/` unless they begin with `flai/cmd`.

Rules written twice:

- `awaitsAnswer` in `mcpserver/server.go` is a copy of the one in `serve/agents_activity.go`, as its comment says. `threads` is below both. `plan.go`, `role.go`, and `agents_test.go` of `serve` call that one too.
- `refusedAgent` in `mcpserver/items_write.go` repeats `flai/cmd/agent.go`, but begins its refusal with `rule:`. `harness` holds the refusals.
- `issueStory` in `mcpserver/issues.go` repeats the steps and refusals of `flai issue story` in `flai/cmd/issue.go`. `issues` and `itemnew` hold the parts.

`EnqueueByOrchestrator` in `mcpserver/queue.go`, which `flai/cmd` calls, needs nothing here. T-4845 of S-1121 moves it to `preview/orchestrator.go`, and this story waits for S-1121.

Rules found only here:

- `server.go`: which threads a move to review resolves or stops on (`threads`), what the kluster shows at review (`kluster`), and which moves are refused. `flai/cmd/move.go` calls the first two through `mcpserver`, as `ResolveAnsweredAtReview`, `OpenThreadsAtReview`, and `NewReviewKluster`.
- `orchestrate.go`: when a release may be published, and what `flai release --pending` answered (`release`).
- `items_write.go`: what the orchestrator may finalize or set (`workitem`).
- `criteria.go`: the evidence of each tick (`itemedit`).
- `shared.go`: the write of `system-flow.yaml` (`manifest`).
- `work.go`: what an idle agent does next (`inbox`).
- `permission.go`: what a write may touch (`guard`, `ask`).

Serving MCP itself, which stays: the options and sessions, the schema cache, the wait loops, the timing, the judge of `gate.go`, and the choice of project in `folder.go`.

Of the tests, only `prime_test.go` is long, at 67 s in whole runs of November. `-short` skips the two tests that take nearly all of it.
