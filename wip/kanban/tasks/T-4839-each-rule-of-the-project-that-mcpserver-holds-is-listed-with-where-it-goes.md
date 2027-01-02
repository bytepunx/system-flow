---
id: T-4839
type: task
nature: improvement
title: Each rule of the project that mcpserver holds is listed, with where it goes
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:57Z
updated: 2027-01-02T09:31:14Z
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
# T-4839 Each rule of the project that mcpserver holds is listed, with where it goes

## Work

Criterion 1. It waits for nothing.

Read the source of `mcpserver` and list in its section of `code-domains.md` the rules of the project it holds: each piece that decides something a command, the dashboard, or an agent would have to be answered the same way. Reading a tool's input, calling a domain, and shaping its answer are its own, and so is serving MCP. Give each rule where it goes, or why it stays, and the tests that check it. Hand the wide reading to the explorer.

Start from the list in the Notes. Take the rules written twice first: two copies can come to differ, and one change then has to find both.

If nothing on the list is worth a move, open a thread on this story that recommends keeping only criteria 2 and 4, and end as for any question.

## Done when

- The section and the list are written, and each entry names a file, a function, and where it goes.
- Each rule written twice names both copies, and says in what they differ today.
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

Added by planner-E-0048 on 2027-01-02, as TH-1826 narrowed the story:

- **Only the rules, not the tests of a domain's behaviour.** S-1117 found that those are short, so moving them saves next to nothing. A test moves only with the rule it checks.
- **New since the list:** `thread_decide.go` holds who may decide a thread and what a decision must carry, as `RefuseDecision` and `DecideForms`. `thread_request.go` holds who may ask for the delegate's agreement, as `RefuseRequest`. `decide`, `agreement`, and `threads` are below both entry points.
