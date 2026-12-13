---
id: S-0954
type: story
nature: feature
title: The host API serves the assistant's conversations and tells the dashboard as a turn starts, writes, and ends
status: done
parent: E-0038
owner: alex
created: 2026-12-11T19:11:07Z
updated: 2026-12-13T02:44:23Z
transitions:
  - to: ready
    at: 2026-12-12T19:10:01Z
    by: alex
  - to: in-progress
    at: 2026-12-13T01:17:25Z
    by: agent-S-0954
  - to: review
    at: 2026-12-13T02:42:31Z
    by: agent-S-0954
  - to: done
    at: 2026-12-13T02:44:23Z
    by: orchestrator
tags: [cli, dashboard]
topics: [agents, assistant]
touches: [flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/notify.go, flai/internal/serve/notify_test.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, flai/internal/hostapi/writes_actions.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/server/events-socket.ts, design/system/flaiover-dashboard.md, docs/operators/settings.md, design/adrs/0374-the-dashboard-reaches-the-operator-s-assistant-through-five-host-methods-reads.md, design/adrs/README.md, flai/internal/serve/assistantwatch.go, flai/internal/serve/assistantwatch_test.go, flai/internal/serve/serve.go, design/system/flai-cli.md, flai/internal/hostapi/guardreads_test.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_test.go, flai/internal/assistant/assistant.go, flai/internal/assistant/assistant_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flaiover/src/lib/events.test.ts, flaiover/src/lib/events.ts, flaiover/src/lib/server/events-socket.test.ts, flaiover/src/routes/api/agent/+server.ts, design/system/strategic-agents.md]
after: [S-0953]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5129
  priced_by: harness
  turns:
    - day: 2026-12-13
      ceremony: 3
      hand_edits: 1
      work: 60
  subagents:
    - type: general-purpose
      runs: 4
      calls: 132
      cost: 8.1378
      last: 2026-12-13T02:05:34Z
  models:
    - model: claude-opus-5-5
      input: 10178
      output: 160053
      cache_read: 23780929
      cache_write: 1642274
      cost: 17.4622
  strategic:
    - kind: orchestrator
      seconds: 128
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 34
          output: 274
          cache_read: 1220928
          cache_write: 174476
          cost: 0.4903
        - model: claude-sonnet-5-5
          input: 14
          output: 94
          cache_read: 205994
          cache_write: 45855
          cost: 0.2127
cost_of_delay:
  value: 42.58
  by: system-flow
  at: 2026-12-12T07:33:22Z
forecast:
  duration: 39m
  delivery: 2026-12-13T02:04:00Z
  basis: "Its own forecast of 39m; 1st in the pull order with an in-progress limit of 2, with nothing ahead of it."
  by: flai
  at: 2026-12-13T01:17:06Z
finalized:
  by: alex
  at: 2026-12-12T19:09:34Z
---
# S-0954 The host API serves the assistant's conversations and tells the dashboard as a turn starts, writes, and ends

## Goal

The dashboard reaches a project only through flai on the host (ADR-0029), so the Assistant page needs host methods for the conversations `flai assistant` keeps and a notice whenever a turn starts, writes, and ends, so that it can show who is working and what is unread without asking on a timer.

## Acceptance criteria

- [x] Reads: `assistant.list` gives each conversation's id, title, last message's time and author, whether it holds an unread reply, and whether a turn is running; `assistant.get` gives one conversation's messages, newest last, from an offset.
- [x] Writes, under the assistant's host action: `assistant.send` starts a conversation or adds the operator's message to one and starts its turn; `assistant.read` marks a conversation read up to a message; `assistant.delete` removes a conversation, refused while its turn runs.
- [x] flai serve tells the dashboard when a turn starts, each time it adds text to the reply, and when it ends, with the conversation's id, and the dashboard's server passes each to the tabs following the project.
- [x] Each method is in the dashboard's allow-list, the contract test covers it, and a flai without them is answered by the dashboard as too old, naming the release that brings them.
- [x] `design/system/flaiover-dashboard.md`'s host API section lists the methods and the notice, and `docs/operators/settings.md` lists the host action.

## Tasks
- T-4036 Tell the dashboard as an assistant turn starts, adds text, and ends
- T-4037 Add the host methods assistant.list, get, send, read, and delete
- T-4038 Allow the assistant's methods in the dashboard and pass its turn notices to the tabs following the project
- T-4039 List the assistant's host methods, its notice, and its host action in the dashboard design and the settings index
- T-4061 Run the dashboard's assistant sends in flai serve and answer once the message is in the conversation

## Notes

The Assistant page and its settings page build on these methods in stories of their own.

### Planning

Touches, and where each came from:

- `flai/internal/serve/assistant.go` and its test, `flai/internal/serve/notify.go` and its test: layout. `notify.go` sends flai serve's notices to the dashboard; the turn runs in `assistant.go`, which S-0953 writes (T-4036).
- `flai/internal/hostapi/assistant.go` and its test, `hostapi.go` (reads), `writes_host.go` (writes), `writes_actions.go` (the action gate), `contract_test.go`: layout and co-change; `flai touches suggest` lists `hostapi/writes.go` and `writes_test.go` beside them (T-4037).
- `flaiover/src/lib/server/agent.ts` and its test, `flaiover/src/lib/server/events-socket.ts`: layout. The method allow-list and the live-events socket each tab follows (ADR-0182) (T-4038).
- `design/system/flaiover-dashboard.md`, `docs/operators/settings.md`: the criteria name them (T-4039).
- Left out: `docs/users/flaiover.md` and `docs/users/flai.md`, which `flai touches suggest` ranks first, since this story adds no page and no command.

`after`: S-0953. The methods read and write the conversation store and start the turns that S-0953 writes in `flai/internal/assistant` and `flai/internal/serve/assistant.go`, behind the `assistant` host action it declares.

Figures:

- Forecast 39m, its delivery kept current by flai serve with the pull order: `flai forecast` as given on 2026-12-12, 116 s per unit of size over 167 done feature stories on claude-opus-5-5 in the large band, times size 20. Kept.
- Cost of delay 42.58 USD a week: `flai cod`, the 39m share of E-0038's 500 USD a week penalty over 7h38m forecast for its 10 open stories without inputs, recomputed on 2026-12-12 after S-0952 was cancelled (the operator deferred the testing and close-out agents on TH-1464). Kept as computed.

### Accepted by the orchestrator

- Verified: 49a409f51d9059d1b166da90fa1e01f79b92c14c
- At: 2026-12-13T02:44:23Z

Verdict: pass
- 1: flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go
- 2: flai/internal/hostapi/assistant.go, flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/writes_actions.go, flai/internal/serve/assistanthost.go, flai/internal/assistant/assistant.go, flai/internal/hostapi/writes_test.go
- 3: flai/internal/serve/assistantwatch.go, flai/internal/serve/serve.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/events-socket.ts, flaiover/src/lib/events.ts
- 4: flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/routes/api/agent/+server.ts, flai/internal/hostapi/guardreads_test.go
- 5: design/system/flaiover-dashboard.md, docs/operators/settings.md
