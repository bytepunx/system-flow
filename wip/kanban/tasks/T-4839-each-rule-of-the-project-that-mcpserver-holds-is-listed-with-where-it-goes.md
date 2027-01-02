---
id: T-4839
type: task
nature: improvement
title: Each rule of the project that mcpserver holds is listed, with where it goes
status: backlog
parent: S-1125
owner: agent
created: 2026-12-31T13:03:57Z
updated: 2027-01-02T09:53:52Z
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

What planner-S-1125 found on 2026-12-31 and again on 2027-01-02, for this task to check and complete. Nothing was compiled. Paths are under `flai/internal/` unless they begin with `flai/cmd`.

### Rules written twice

One is done already. S-1136 moved `awaitsAnswer` to `threads`, as `Thread.AwaitsAnswerTo`. The function of that name left in `serve/agents_activity.go` only calls it.

| Rule | In `mcpserver` | The other copy | How they differ |
|------|----------------|----------------|-----------------|
| Making a story from an issue, and committing the issue that names it | `issueStory` and `commitLinkedIssue` in `issues.go` | `newIssueStoryCmd` and `commitLinkedIssue` in `flai/cmd/issue.go` | The command can commit the new story and tells `storygit.CommitRefusal` of the close-out job it runs in |
| Which story a session is recorded for | `recordingStory` in `issues.go` | `recordingStory` in `flai/cmd/issue.go` | The environment against the server's options |
| Committing a written file on the story's branch and widening its touches | `commitWritten` in `issues.go` | `commitForStory` in `flai/cmd/storycommit.go` | The words of a failure |
| What the orchestrator may finalize, and which cost of delay it may set | `finalizes` and `setsCostOfDelay` in `items_write.go` | `orchestratorFinalizes` and `orchestratorSetsCostOfDelay` in `flai/cmd/edit.go` | Arguments against flags in the words. The command also refuses an empty revenue or penalty, which the tool's input cannot give |
| An agent's options its harness refuses | `refusedAgent`, `refusedStoryAgent`, and `refusedNewStoryAgent` in `items_write.go` | The same names in `flai/cmd/agent.go` | The command begins with `rule:`, and what it says to do names flags |
| The task an evidence names | `taskEvidence` in `criteria.go` | `taskEvidence` in `flai/cmd/criteria.go` | The command begins with `rule:` |
| Whether flai serve started a session | `servedSession` in `shared.go` | `mover` in `flai/cmd/move.go`, `preferenceKind` in `flai/cmd/preference.go`, `servedPublishHeld` in `flai/cmd/release.go` | The last does not ask for a role, and S-1241 moves it. Keep each answer as it is |
| A move only a parent's cancellation makes | `cascadeOnly` in `server.go` | `cascadeOnly` in `workitem/rules.go` and in `hostapi/writes_describe.go` | None |
| The state an item is committed to | `committedTo` in `server.go` | `intoEffect` in `hostapi/writes_describe.go`, which takes the effect | None for the commit effect |

Where two copies differ only in how they name an argument, `DecideForms.Leaves` in `thread_decide.go` shows a way: the rule takes a function that spells it.

`EnqueueByOrchestrator` in `mcpserver/queue.go`, which `flai/cmd` calls, needs nothing here. T-4845 of S-1121 moves it to `preview/orchestrator.go`, and this story waits for S-1121.

### Rules found only here

- `server.go`: which threads a move to review resolves or stops on, what the kluster shows at review, and which moves are refused. `flai/cmd/move.go` calls the first two through `mcpserver`, as `ResolveAnsweredAtReview`, `OpenThreadsAtReview`, and `NewReviewKluster`.
- `orchestrate.go`: when a release may be published, and what `flai release --pending` answered (`release`).
- `criteria.go`: that each tick has its evidence and no more (`itemedit`).
- `shared.go`: the write of `system-flow.yaml` (`manifest`), whose `AddShared` and `RemoveShared` nearly do it already.
- `work.go`: what an idle agent does next (`inbox`).
- `permission.go`: what a write may touch (`guard`, `ask`).
- `thread_decide.go` and `thread_request.go`: who may decide a thread, what a decision must carry, and who may ask for the delegate's agreement, as `RefuseDecision`, `DecideForms`, and `RefuseRequest`.

### Where imports decide the home

`flai/domains.yaml` rules out some of the homes that come to mind:

- **The review's threads go to `sendback`, not `threads`.** They read `sendback.AtReview` and `inbox.Summarize`, which `threads` may not import.
- **`kluster` may not import `hostapi`,** which `reviewEvidence` reads the names of two host actions from. Pass in whether each is on.
- **`decide` and `agreement` may not import `guard`.** `RefuseDecision`, `RefuseRequest`, and `servedSession` read its mark of flai serve. They fit in `guard`, with `SessionEnv`, or the mark moves lower. `DecideForms` needs no `guard` and fits in `decide`.
- **`issues` may not import `itemnew`,** so the steps of `issueStory` go to `itemnew`.

### What stays

Serving MCP itself: the options and sessions, the schema cache, the wait loops, the timing, the judge of `gate.go`, and the choice of project in `folder.go`.

As TH-1826 narrowed the story, the tests of a domain's behaviour stay too. S-1117 found that they are short, so moving them saves next to nothing. A test moves only with the rule it checks.
