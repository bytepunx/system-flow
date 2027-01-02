---
id: D-0869
title: A flaiover test of a panel that runs on real timers waits for what it asserts with vi.waitFor and puts the panel's give-up seconds away, since a loaded host outlasts both a fixed 20 ms wait and a 50 ms give-up
kind: cause
sources: [I-0557, S-1146, I-0053, S-0264, I-0655]
topics: [testing, flaiover, dashboard, sveltekit, code]
paths: [flaiover/src/lib/components/HostPanel.svelte.test.ts, flaiover/src/lib/components/HostProcesses.svelte.test.ts]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: [S-1160]
---

# D-0869 A flaiover test of a panel that runs on real timers waits for what it asserts with vi.waitFor and puts the panel's give-up seconds away, since a loaded host outlasts both a fixed 20 ms wait and a 50 ms give-up

Two tests of `HostPanel.svelte.test.ts` each stopped the close-out of a story that does not touch the panel (I-0557). They slept a fixed 20 ms, then read a message the page had not drawn yet.

S-1146 fixed it in the test file alone. It found that the wait was only half the fault. From its Decisions (`wip/archive/agents/S-1146.md`):

> With the fixed 20 ms wait it failed on a message that was not drawn. With a wait for the message and the 50 ms give-up kept it still failed, after 4 s, since the panel had given up. So both the waits and the give-up change, and HostPanel.svelte does not.

So a test of a flow with real timers, such as a reconnect after a restart or an upgrade, does three things:

- It waits for the outcome. `eventually` in that file calls `flushSync` and the assertion inside `vi.waitFor`, for at most 4 s.
- It mounts the panel with `reconnectGiveUpMs: 3000`. Only a test of giving up itself uses a short one, 50 ms.
- It shows the fault without a loaded host, by having the first poll fail after 80 ms. That test fails with the old wait, and with the old give-up alone.

S-0264 had made the same fix to the reconnect tests of `HostProcesses.svelte.test.ts` (I-0053, D-0196), and S-1146 met the fault in `HostPanel.svelte.test.ts` three months later.

I-0655, open on 2027-01-02, records what is left in `HostProcesses.svelte.test.ts`: two tests still wait a fixed 2 ms and then read the last request. On a loaded host the last request is a poll, not the POST. The issue proposes finding the POST among the calls.

D-0835 is the same rule for a fake flai's connection.

Sources: I-0557; S-1146 (`wip/archive/agents/S-1146.md`, Decisions); I-0053; S-0264; I-0655.
