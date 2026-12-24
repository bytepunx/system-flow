---
id: T-4497
type: task
nature: improvement
title: HostAgentNotice draws Set the agent and Stop the agent through Actions in place of what to do on the host
status: done
parent: S-1037
owner: alex
created: 2026-12-23T21:02:50Z
updated: 2026-12-24T16:43:23Z
transitions:
  - to: ready
    at: 2026-12-24T16:38:55Z
    by: system-flow
  - to: in-progress
    at: 2026-12-24T16:38:55Z
    by: system-flow
  - to: done
    at: 2026-12-24T16:42:54Z
    by: agent-S-1037
stream: S-1037
tags: [dashboard]
touches: [flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts]
after: [T-4413]
usage:
  source: log
  seconds: 239
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 138
      output: 13012
      cache_read: 2654907
      cache_write: 66428
      cost: 1.2188
---
# T-4497 HostAgentNotice draws Set the agent and Stop the agent through Actions in place of what to do on the host

## Work

Rows C47 and C48, which TH-1582 group 2f added to this story (`design/system/flaiover-dashboard.md` § Actions a message carries):

- C47, `HostAgentNotice.svelte` lines 112–113: in place of "set the agent's command on the host with `flai serve agent set`", draw a `settings.agent` action through S-1032's `Actions.svelte`, or a link to the Settings page where it is set, as ADR-0402 decides for a setting with a page.
- C48, lines 137–140: in place of "stopping an agent is done on the host", draw an `agent.stop` action for the agent, followed by the agent dots.

Both are gated on their host action as `Actions.svelte` gates every action. Add the component's examples file if `flai check` asks for it.

## Done when

- [ ] `HostAgentNotice.svelte` names no command for the operator to type.
- [ ] Its test finds the two buttons, and finds them gated while their host action is off.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 2f. First layer, beside T-4413: it uses `Actions.svelte`, not `HostActionNotice.svelte`.
