---
id: I-0557
title: "HostPanel.svelte.test.ts's upgrade-reconnect test fails at random under load: settleThrough(20) ends before the message renders"
class: defect
status: open
count: 2
cost: 9m
first_reported: 2026-12-25T23:13:22Z
last_reported: 2026-12-30T06:57:36Z
updated: 2027-01-02T08:59:04Z
---

# I-0557 HostPanel.svelte.test.ts's upgrade-reconnect test fails at random under load: settleThrough(20) ends before the message renders

## Description
HostPanel.svelte.test.ts's upgrade-reconnect test fails at random under load: settleThrough(20) ends before the message renders

## Instances

### 2026-12-25T23:13:22Z
Story: S-1045.
S-1045's close-out (job S-1045-20261225T230428Z) stopped at the flaiover tier on one test of 4091: src/lib/components/HostPanel.svelte.test.ts "says what changed when an upgrade reconnects to a different version", line 378. There, `document.querySelector('[data-testid="host-panel-message"]')` was null after `await settleThrough(20)`. The integration tier was running beside it. S-1045 does not touch HostPanel, and the test passed on its own straight after with the MCP test tool. The test waits a fixed number of ticks rather than for the message, so a slow tick under load fails it.

### 2026-12-30T06:57:36Z
Story: S-1048.
S-1048's close-out (job S-1048-20261230T064955Z, at 65d994731) stopped at the flaiover tier on one test of 4277: HostPanel.svelte.test.ts "treats a restart that drops the connection as proceeding, then reports what reconnected", expected null not to be null, which is a second test in the same file with the same fixed-tick wait. S-1048 does not touch HostPanel, and the file passed on its own straight after with the MCP test tool.

## Remediation

Story S-1146 remediates this issue, created from it at 2027-01-02T08:59:04Z.
