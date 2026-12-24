---
id: S-1061
type: story
nature: improvement
title: The operator's reply on a thread on a story in review sends the story back to in-progress and starts its agent on the thread
status: backlog
parent: E-0045
owner: alex
created: 2026-12-24T17:01:52Z
updated: 2026-12-24T17:52:37Z
transitions: []
tags: [cli, conventions]
topics: [threads, acceptance, workflow, strategic-agents]
touches: [flai/internal/serve/agents_restart.go, flai/internal/threads, design/system/workflow.md, design/system/flai-cli.md, design/conventions/strategic-agents.md, template/design/conventions/strategic-agents.md, docs/operators/index.md, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/thread_sendback_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 42
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 63
          cache_read: 317757
          cache_write: 30045
          cost: 0.1322
draft: true
forecast:
  duration: 1h
  delivery: 2026-12-25T15:38:00Z
  basis: "Its own forecast of 1h; 35th in the pull order with an in-progress limit of 4, behind S-1014, S-1034, S-1035, S-0241, S-1036, S-1038, S-1039, S-1040, S-1041, S-1042, S-1043, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1056, S-1057 and S-1060."
  by: flai
  at: 2026-12-24T17:52:37Z
---
# S-1061 The operator's reply on a thread on a story in review sends the story back to in-progress and starts its agent on the thread

## Goal

When the operator replies on an open thread on a story in review or in the validating lane, or on one of its tasks, flai sends the story back to in-progress, naming the thread, and flai serve starts the story's agent on it. A finding such as "criterion 5 not met" is then worked by the agent that can fix it, rather than left in review for the operator to settle by hand.

## Acceptance criteria

- [ ] The operator's reply on an open thread on a story in `review` or `validate`, or on one of its tasks, moves the story to `in-progress` with a send-back whose reason names the thread and quotes the reply's first line.
- [ ] flai serve then starts the story's agent once for that send-back, in its last run's session, told the thread, as `startSentBack` (`flai/internal/serve/agents_restart.go`) does for a failing required check (ADR-0167), or in a new session told to take the story up when its last run has none. It spends no automatic restart.
- [ ] Resolving the thread with no reply, waiving a criterion (`flai criteria waive`), and accepting the story send nothing back. A reply on a thread on a story in another state moves nothing.
- [ ] The agent started on the thread works what it asks, replies on the thread with what it changed and the commit, and moves the story to review again. `design/conventions/strategic-agents.md` (and its template copy) has the orchestrator resolve its finding's thread once the finding is gone at the new head, and words a "not met" thread so that it names what the agent is to do.
- [ ] Tests cover the success path and its failure paths: a reply on a story in review sends it back and starts its agent; a reply on a story in validate does the same; a resolve alone, a waiver, and a reply on a story in progress send nothing back; a story whose send-back is refused, such as a blocked story, leaves the thread open and says why on it; an agent whose last run has no session gets a new one; the agent host action being off starts nothing and logs it.
- [ ] `design/system/workflow.md`, `design/system/flai-cli.md`, and the operators guide (`docs/operators/index.md`) say that the operator's reply on a review thread sends the story back to its agent.

## Tasks
- T-4511 The threads package finds the operator's reply on a thread since a story entered its state, apart from a resolve
- T-4512 The orchestrator's not-met thread names what the agent is to do, and the orchestrator resolves it once the finding is gone at the new head
- T-4513 flai serve sends a story in review or validate back to in-progress on the operator's reply on a thread on it
- T-4514 flai serve starts the story's agent once on a thread send-back, in its last session or a new one, spending no automatic restart
- T-4515 The workflow design, the CLI design, and the operators guide say the operator's reply on a review thread sends the story back to its agent

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 1). See E-0045's Notes for the analysis.

S-1032 (TH-1623) and S-1033 (TH-1624) each sat in review with an orchestrator finding that a criterion was not met. Their agents' sessions had ended at the move to review, nothing started them again, and the operator accepted both with the gaps in place.

S-1063 (the wake on any reply) covers threads on stories in other states and threads other agents own. This story is the review case, which also needs the send-back.

Open for planning: whether a reply that only acknowledges, with no request, should still send the story back. The operator's words were that review threads the operator responds to send the story back, so the criteria say every reply does.

### Planning

Planned by planner-E-0045 on 2026-12-24, from the code as an explorer read it.

What the code does today:

- `resume` (`flai/internal/serve/agents_restart.go`) starts a run again only when it ended `asked`. A run that moved its story to review is judged `worked` (`judgeIn`, `agents_launch.go`), so nothing wakes it.
- `startSentBack` and its three helpers start an agent after a forge, queue, accept, or kluster send-back. They run from `look` in `agents_launch.go`.
- `sendback.ByHand` and its text (`flai/internal/sendback/sendback.go`) are what a move back by hand writes. This story's send-back takes the same path, as flai, with the thread named.
- `threads.Resolve` appends a "Resolved:" entry, so a resolve looks like a reply unless the helper tells them apart (criterion 3).

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/agents_restart.go`, `design/system/workflow.md`, `design/system/flai-cli.md`, `design/conventions/strategic-agents.md`, `docs/operators/index.md` | Declared. |
| `flai/internal/threads` | Declared, a folder. Kept because the story declared it. Its tasks name `threads.go` and `threads_test.go`, which replace it in the story's claim (ADR-0096). |
| `template/design/conventions/strategic-agents.md` | Declared. No such path exists: the template's copy is `template/root/design/conventions/strategic-agents.md`, added below. Kept since the story declared it. The plan thread proposes dropping it. |
| `flai/internal/threads/threads.go`, `threads_test.go` | Layout. They hold the helper that finds the operator's reply since the story entered its state, telling a resolve apart. |
| `flai/internal/serve/thread_sendback.go`, `thread_sendback_test.go` | Layout, new. The pass that sends the story back, beside the other send-back passes. |
| `flai/internal/serve/agents_launch.go` | Layout. `look` calls the new pass before `startSentBack`. |
| `flai/internal/serve/agents_restart_test.go` | Layout. The agent's start is tested here. |
| `flai/internal/sendback/sendback.go`, `sendback_test.go` | Layout. The send-back's reason names the thread and quotes the reply. |
| `template/root/design/conventions/strategic-agents.md`, `template/CHANGELOG.md` | Co-change. Each convention change lands in the template in the same story, with a changelog line. |

Not taken: `flai/internal/serve/agents_activity.go`. S-1063 widens `answered` there for every owner, and this story needs only the review case.

No folder touch beyond the declared one. Write the convention change as a bullet of its own under § Accepting a story, since S-1062 and S-1067 also change `strategic-agents.md`.

`after`: none. S-1063 builds on this story's send-back for a story in review or validate.

Figures:

- Forecast 1h, raised from `flai forecast`'s 26m at size 13 (6 criteria, 7 touches). The plan names 17 touches. The work is a serve pass, a send-back, an agent start, a convention, and six failure paths to test. S-1039, a comparable host method with a thread action, took about 1h.
- Cost of delay: none yet. Neither this story nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, on the epic.
