---
id: T-4109
type: task
nature: feature
title: Show the assistant's permissions on its Settings tab, and offer those that are off beside the message box
status: done
parent: S-0970
owner: alex
created: 2026-12-16T01:51:18Z
updated: 2026-12-16T02:40:05Z
transitions:
  - to: ready
    at: 2026-12-16T02:36:54Z
    by: system-flow
  - to: in-progress
    at: 2026-12-16T02:36:54Z
    by: system-flow
  - to: done
    at: 2026-12-16T02:40:05Z
    by: agent-S-0970
stream: S-0970
tags: []
touches: [flaiover/src/lib/components/AssistantSettings.svelte, flaiover/src/lib/components/AssistantSettings.svelte.test.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, flaiover/src/lib/assistant.ts, flaiover/src/lib/assistant.test.ts, flaiover/src/routes/assistant/+page.svelte, flaiover/src/routes/assistant/page.svelte.test.ts, flaiover/src/routes/api/assistant/+server.ts, "flaiover/src/routes/api/assistant/[id]/+server.ts", flaiover/src/routes/api/assistant/assistant.test.ts]
after: [T-4108]
usage:
  source: log
  seconds: 191
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 2238
      output: 7196
      cache_read: 864842
      cache_write: 58795
      cost: 0.7961
---
# T-4109 Show the assistant's permissions on its Settings tab, and offer those that are off beside the message box

## Work

- List each `roles.assistant.permissions.<p>` setting flai answers as a switch on the assistant's Settings tab, with what it allows and its risk, saved on its own through `settings.manifest`, and disabled while the settings host action is off.
- Beside the message box, offer each permission that is off as a box to allow it for this message, cleared once the message is sent.
- Show nothing of either for a flai that lists no permissions.

## Done when

- The component and route tests cover a permission turned on, one refused, one allowed for a message, and an older flai.

## Notes
