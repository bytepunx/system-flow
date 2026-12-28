---
id: D-0798
title: A criterion that puts an action in place of a typed command is met only by a button at each place it names, not by reworded text
kind: answer
sources: [TH-1637, S-1037]
topics: [dashboard, flaiover, acceptance, planning]
paths: [flaiover/src/lib/components/HostActionNotice.svelte, flaiover/src/lib/components/HostAddresses.svelte, flaiover/src/lib/components/HostProcesses.svelte, flaiover/src/lib/components/HostPanel.svelte]
date: 2026-12-28
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0798 A criterion that puts an action in place of a typed command is met only by a button at each place it names, not by reworded text

The operator sent S-1037 back from review on 2026-12-24 because some places its criterion 2 names had lost their command but gained no button. From TH-1637:

```text
Criterion 2 must be met correctly - add the missing button/action link and do not simply change the text.
```

S-1037's agent had pointed `HostAddresses`' save message at a Turn on elsewhere on the page, and had the Host page's messages say to reload the page. After the send-back, the first draws **Turn on dashboard** itself, and the others carry **Check again** (`wip/archive/agents/S-1037.md`, Decisions).

So a story's agent on such a criterion gives each place its own button, even when the same button stands elsewhere on the page. The one exception S-1037 kept is a step that only a shell can take, such as turning on `settings` ([ADR-0039](../adrs/0039-a-settings-host-action-turned-on-only-in-a-shell-lets-the-dashboard-change-the.md)).

Sources: TH-1637, S-1037.
