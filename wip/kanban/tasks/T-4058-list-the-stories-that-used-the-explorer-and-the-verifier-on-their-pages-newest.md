---
id: T-4058
type: task
nature: feature
title: List the stories that used the explorer and the verifier on their pages, newest first, from usage.subagents
status: done
parent: S-0958
owner: alex
created: 2026-12-12T00:31:02Z
updated: 2026-12-12T08:21:38Z
transitions:
  - to: ready
    at: 2026-12-12T08:08:18Z
    by: agent-S-0958
  - to: in-progress
    at: 2026-12-12T08:08:18Z
    by: agent-S-0958
  - to: done
    at: 2026-12-12T08:21:38Z
    by: agent-S-0958
stream: S-0958
tags: [dashboard]
touches: [flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, "flaiover/src/routes/api/agents/[agent]/+server.ts", "flaiover/src/routes/api/agents/[agent]/agents.test.ts", flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, design/components/flaiover/src/lib/components/StoryAgentsPage.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-4056]
usage:
  source: log
  seconds: 780
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 125
      output: 563
      cache_read: 6246075
      cache_write: 140375
      cost: 2.5546
---
# T-4058 List the stories that used the explorer and the verifier on their pages, newest first, from usage.subagents

## Work

S-0950 built the Explorer and Verifier pages with an empty story list: `SubAgentView` in `flaiover/src/lib/storyagents.ts` carries `stories` and `recorded: false`, and the page says flai records no sub-agent use yet. Fill it from the host read `usage.subagents` that T-4057 adds, and wait for it for that reason.

- `flaiover/src/routes/api/agents/[agent]/+server.ts`: call `usage.subagents` with the page's type, `explorer` or `verifier`, the names the Agent call's `subagent_type` gives.
- `flaiover/src/lib/storyagents.ts`: each story entry with its ID, title, state, last transition, runs, calls, and cost, newest first; `recorded` true once the read answers.
- `flaiover/src/lib/components/StoryAgentsPage.svelte`: list them, each story linking its card; with none, say no story's usage records the role, not that flai records none. Keep its examples in `design/components/` in step with its props.
- `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`: in the Explorer's and Verifier's sections S-0950 wrote, say where the list comes from, and drop the line that says flai records no sub-agent use.

Its tests cover a page with explorer and verifier stories and a page with none.

## Done when

The Explorer and Verifier pages list the stories whose usage records the role, newest first, and say so plainly when none does; both documents describe it; and `flai test` passes on the changed paths.

## Notes
