---
id: T-4641
type: task
nature: improvement
title: An agent's stream, a story's last log line, and an open question link the IDs they name
status: done
parent: S-1083
owner: agent
created: 2026-12-29T22:00:13Z
updated: 2026-12-30T11:12:30Z
transitions:
  - to: ready
    at: 2026-12-30T11:08:02Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T11:08:02Z
    by: system-flow
  - to: done
    at: 2026-12-30T11:12:30Z
    by: agent-S-1083
stream: S-1083
tags: [dashboard]
touches: [flaiover/src/lib/components/AgentStream.svelte, flaiover/src/lib/components/AgentStream.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/lib/components/OpenQuestions.svelte, flaiover/src/lib/components/OpenQuestions.svelte.test.ts, flaiover/src/lib/idlinks.ts, flaiover/src/lib/idlinks.test.ts, design/system/flaiover-dashboard.md]
after: [T-4640]
usage:
  source: log
  seconds: 268
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 288
      output: 4419
      cache_read: 712158
      cache_write: 48254
      cost: 0.618
---
# T-4641 An agent's stream, a story's last log line, and an open question link the IDs they name

## Work

Criteria 3 and 5. It waits for the refusal task, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732).

- `AgentStream.svelte`: each line's text through `LogText`, in a list item that keeps white space, so `LogText` must add none of its own there.
- `ActivityView.svelte`: the last log line's text. `OpenQuestions.svelte`: each question's words.
- `lib/idlinks.ts`, S-1048's: `splitIds` leaves an ID directly before or after `…` as text. flai cuts a stream line, a conversation's title, and a search snippet at a character count, so `S-1083` may arrive as `S-108…` and `MS-1083` as `…S-1083`, each of which would link to another story. A whole ID beside `…` cannot be told from a cut one, so it stays text too.
- `design/system/flaiover-dashboard.md`: one paragraph of its own, `Cut IDs`, under S-1048's `### Links to artifact IDs`, stating that rule and why.
- E-0044's Notes: one line under `#### Cannot hold a link: left as text`, saying why an ID beside `…` stays text. Write it through flai, with `item_edit`.

## Done when

- The tests find a link for an ID in a stream line, a log line, and a question, and a stream line with line breaks and leading spaces keeps them.
- Tests also cover a line that reports an error, a line cut inside an ID, a log line that keeps its line breaks, and a story with nothing logged, which still says so.
- Unit tests of `splitIds` cover an ID directly before `…` and one directly after it, which stay text, and an ID with a space between it and `…`, which links.
- The design document and E-0044's Notes state the rule.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. Changed by planner-S-1083 on 2026-12-30, as approved on TH-1741.
