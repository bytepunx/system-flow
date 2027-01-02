---
id: T-5079
type: task
nature: remediation
title: The log page shows an agent run's log as what the agent said and did, with the raw log below it
status: backlog
parent: S-1176
owner: alex
created: 2027-01-02T12:45:00Z
updated: 2027-01-02T12:52:42Z
transitions: []
stream: S-1176
tags: [flaiover, tests]
touches: [flaiover/src/lib/logs.ts, flaiover/src/lib/activity.ts, flaiover/src/lib/server/logs.ts, flaiover/src/routes/api/log/entries/+server.ts, flaiover/src/routes/api/log/entries/entries.test.ts, flaiover/src/lib/components/LogViewer.svelte, flaiover/src/lib/components/LogViewer.svelte.test.ts, flaiover/src/lib/components/AgentStream.svelte, flaiover/src/lib/components/AgentStream.svelte.test.ts, design/components/flaiover/src/lib/components/LogViewer.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-5078]
---
# T-5079 The log page shows an agent run's log as what the agent said and did, with the raw log below it

## Work

It waits for T-5078, whose `log.entries` it reads, and uses `agent_run` from T-5077.

- `LogRead` in `flaiover/src/lib/logs.ts` gains `agent_run`.
- A route of its own, `GET /api/log/entries?path=&after=`, asks flai's `log.entries` through a function in `flaiover/src/lib/server/logs.ts`, beside `logRead` and made as it is. `GET /api/agent-stream/[story]` stays as it is.
- `AgentStream.svelte` can follow a log by its path in place of a story's agent, from what the new route answers. Its labels then say the run's rather than a story's agent's. Its other uses stay as they are.
- `LogViewer.svelte` shows, for a log whose read says `agent_run`, the run's entries first and open, and the raw contents under them, folded. Any other log shows as it does today.
- When flai refuses the entries, the raw log shows as it does today, with flai's words for the refusal above it.
- When flai refuses the log itself, as it does a turn's while the assistant is off, the page shows flai's words once and asks for no entries.
- Add an example of an agent run's log to `LogViewer.examples.json`, with its answers.

In `design/system/flaiover-dashboard.md`, say it in the rows of `/ops/log` and `GET /api/log`, and give the new route a row of its own, which `design-routes.test.ts` asks for. In `docs/users/flaiover.md`, say it under "A log", in a paragraph of its own, with a sentence that the log of an assistant's answer opens only while the assistant is on.

## Done when

- A component test opens an agent run's log and finds what the agent said, the tools it called, and how the session ended, in words, with the raw log folded below.
- Tests cover the other cases: a log that is no agent run's asks for no entries; entries flai refuses, with the raw log still there; a turn's log refused while the assistant is off, with flai's words; and a log that is not there yet.
- A route test covers `path` and `after` passed to flai, a missing path and a wrong offset refused before flai is asked, flai's refusal kept in its words, and a host flai without the method.
- The tests of every page that draws `AgentStream` or `LogViewer` pass, such as the activity page's, `StoryAgent`'s, and the role pages'.
- `flai check --strict` passes on the component's examples.
- `flai test` passes on the changed paths.

## Notes
