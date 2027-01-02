---
id: S-1176
type: story
nature: remediation
title: The assistant chat's failed-turn notice names the turn's log as a host path the operator cannot open from the dashboard
status: backlog
owner: alex
created: 2027-01-02T08:59:37Z
updated: 2027-01-02T12:58:33Z
transitions: []
tags: [cli, flaiover]
topics: [assistant, agents, dashboard]
touches: [design/adrs/README.md, flai/internal/hostapi/logs.go, flai/internal/hostapi/logs_test.go, flai/internal/hostapi/writes_actions.go, flai/internal/hostapi/guardreads_test.go, flai/internal/guard/hostapi_test.go, flai/internal/serve/stream.go, flai/internal/serve/stream_test.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/logs.ts, flaiover/src/lib/activity.ts, flaiover/src/lib/server/logs.ts, flaiover/src/routes/api/log/entries/+server.ts, flaiover/src/routes/api/log/entries/entries.test.ts, flaiover/src/lib/components/LogViewer.svelte, flaiover/src/lib/components/LogViewer.svelte.test.ts, flaiover/src/lib/components/AgentStream.svelte, flaiover/src/lib/components/AgentStream.svelte.test.ts, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/components/flaiover/src/lib/components/LogViewer.examples.json, design/components/flaiover/src/lib/components/AssistantChat.examples.json, design/system/strategic-agents.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0537-the-assistant-chat-s-failed-turn-notice-names-the-turn-s-log-as-a-host-path-the.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 416
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 58
          output: 46478
          cache_read: 7038605
          cache_write: 660897
          cost: 7.6247
    - kind: orchestrator
      seconds: 181
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 31
          output: 169
          cache_read: 2228993
          cache_write: 172759
          cost: 3.0098
cost_of_delay:
  inputs:
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:37Z
  value: 10
  by: planner-S-1176
  at: 2027-01-02T12:45:47Z
forecast:
  duration: 1h30m
  delivery: 2027-01-04T17:56:00Z
  basis: "Its own forecast of 1h30m; 49th in the pull order with an in-progress limit of 2, behind S-0998, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157, S-1158, S-1161, S-1162, S-1163, S-1164, S-1165, S-1168, S-1169, S-1170, S-1171, S-1172, S-1173, S-1174 and S-1175."
  by: flai
  at: 2027-01-02T12:58:16Z
finalized:
  by: orchestrator
  at: 2027-01-02T12:58:33Z
---
# S-1176 The assistant chat's failed-turn notice names the turn's log as a host path the operator cannot open from the dashboard

## Goal

This story remediates [I-0537](../../../design/issues/I-0537-the-assistant-chat-s-failed-turn-notice-names-the-turn-s-log-as-a-host-path-the.md), "The assistant chat's failed-turn notice names the turn's log as a host path the operator cannot open from the dashboard". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0537 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0537 is closed with `flai issue close I-0537 --reason` saying what fixed it

## Tasks
- T-5077 log.read reads the log of an assistant's turn while the assistant may run, and says when a log is an agent run's
- T-5078 log.entries reads an agent run's log by its path, as the entries the dashboard shows of a run, and no agent may ask for it
- T-5079 The log page shows an agent run's log as what the agent said and did, with the raw log below it
- T-5080 The chat's notice of a failed turn is held to its log link by a test and described in the guides, and I-0537 is closed

## Notes

Cost of delay inputs set by flai from I-0537. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:41:33Z, 8.7 days before this story).

### Planning

**Cause, read in the code.** The issue says the chat shows the log's path with no link. The code says otherwise: since S-0785 the chat's markdown (`flaiover/src/lib/markdown.ts`) makes each log path a link to the log page, `/ops/log`. That page asks flai for the log, and `agentLogOwned` in `flai/internal/hostapi/logs.go` refuses it. It knows the logs of stories' agents, of the strategic agents, and of roles by name, but not an assistant's turn, whose log is named for its conversation. So the operator ends on a refusal. This was read and not tried, since a planner may not call `log.read`. Were the log served, the page would show raw stream-json, which the issue also says the operator cannot read.

**Solution.** `log.read` reads an assistant's turn's log, and the log page shows any agent run's log as the short entries the dashboard already makes of a run, with the raw log folded below. The notice's words stay, since a shell prints them too. The reason a turn ended is already in them, and S-1148 corrects the one that was wrong, a turn that flai serve's restart cut.

**Who may read a turn's log.** It holds the operator's conversation, so ADR-0374's rules for conversations hold for it, as the orchestrator decided on TH-1910.

- No agent reads it. The entries come from a read of their own, `log.entries`, which like `log.read` stays off the guard's list of reads any agent may make. `agent.stream` is on that list and stays as it is.
- It is read only while the assistant may run. Both reads refuse it otherwise, in the words that say what is off. Other logs are read as before.

**Found beside it, and left out.** `agent.stream` with the role `assistant` already answers the newest turn to any agent, and while the assistant is off, since S-0420 let it take any role's name. The Assistant page's run under way uses it. T-5077's ADR says so. TH-1910 proposes a story of its own for it.

**ADR.** ADR-0300 lists the logs `log.read` reads, and ADR-0374 says who reads a conversation and when, so an ADR that refines both adds the assistant's turns and `log.entries`. T-5077 writes it.

**Left as it is.** The runs on the assistant's page, `/workflow/assistant`, still show why each failed and no link to its log, since the issue names the chat.

**Touches.** The story declared none.

- Goal, from what the issue names: `flai/internal/hostapi/logs.go`, `flaiover/src/lib/components/LogViewer.svelte`, the issue's file, and `design/issues/summary.md`.
- Layout: `flai/internal/serve/stream.go`, which makes the entries; `writes_actions.go` and `flai/cmd/serve_actions.go`, through which `log.entries` reaches it; the new route `/api/log/entries` with its test, and `flaiover/src/lib/server/logs.ts`, which ask for them; `AgentStream.svelte`, `$lib/logs.ts`, and `$lib/activity.ts`, which read and draw them; the tests beside each; and the examples of `LogViewer` and `AssistantChat`.
- Design, from the lists a new host method joins, as D-0612 and `code-quality.md` name them: `guardreads_test.go`, `flaiover/src/lib/server/agent.ts`, and `design/system/flai-cli.md`. `flai/internal/guard/hostapi_test.go` is for the test that the guard refuses an agent both reads.
- Design, from the documents that state these behaviors: `design/system/strategic-agents.md`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, which tells the operator, and `design/adrs/README.md` for the new ADR, whose own file has no name yet.
- Co-change, from `flai touches suggest` on the code, confirmed the tests, `serve_actions.go`, `activity.ts`, `agent.ts`, and the two dashboard documents.
- Taken out since the first plan, because `agent.stream` no longer changes: `hostapi.go`, `hostapi_test.go`, `writes_test.go`, and the route `/api/agent-stream/[story]` with its test.
- Left out of what co-change lists: `flai/internal/assistant`, `flai/internal/serve/assistant.go`, `assistanthost.go`, and `AssistantChat.svelte`, since the notice, how it is drawn, and how flai judges whether the assistant may run stay as they are; `writes.go`, `writes_methods.go`, and `writes_test.go`, since the method's spec and its coverage go beside its code; and the pages and panels that draw a stream, whose use of it does not change.

**Forecast.** 1h30m, where flai says 1h18m: its median for a large remediation story, times 31 for 29 touches and 2 criteria. It counts files, and the revised plan adds a method, a route, and a refusal in two reads to much the same files. S-0785, which added one log read, the log page, and its links, took 1h12m of agent time, and S-0954, which added the assistant's five methods, took 1h25m. The delivery is flai's, moved by the same 12 minutes.

**Cost of delay.** flai's 10 USD a week stands: 4 minutes lost per weekly cycle at 150 USD an hour. It rests on one occurrence.

**After.** None. S-1149 changes the same chat tests, examples, and documents, for a step shown under a failed turn, and S-1120, S-1122, and S-1128 move code of flai's host API and of flai serve to other packages. None writes anything this story reads.
