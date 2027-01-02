---
id: D-0805
title: "The operator's reply on a thread sends a story back even while the merge queue holds it or a validating lane job runs on it; S-1061 left it so, since no simple signal says either and the reply asks for the agent's work"
kind: decision
sources: [S-1061, T-4513, S-1140]
topics: [threads, acceptance, workflow, merge-queue, flai]
paths: [flai/internal/serve/thread_sendback.go, design/system/workflow.md]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0805 The operator's reply on a thread sends a story back even while the merge queue holds it or a validating lane job runs on it; S-1061 left it so, since no simple signal says either and the reply asks for the agent's work

Since S-1061, flai serve sends a story that waits for its acceptance back to in-progress on the operator's reply on an open thread on it ([workflow.md](../system/workflow.md#a-reply-on-a-thread-of-a-story-waiting-for-its-acceptance-s-1061)). The design says which states and replies count. It does not say what happens when the merge queue holds the story, or when a job of the validating lane runs on it.

From S-1061's narrative (`wip/archive/agents/S-1061.md`, Decisions):

> T-4513: every state of the waiting kind counts (review and the lane), and a story the merge queue holds or a lane job runs on is not skipped: no simple signal exists, and the operator's reply asks for the agent's work.

So `sendBackOnReplies` in `flai/internal/serve/thread_sendback.go` reads the story's state and its threads only, and never the queue or the jobs. A reply on such a story takes it out of the acceptance under way. A later story that wants the pass to wait for a batch or a lane job has to add that signal first. To leave a finding's thread without a send-back, the operator resolves it instead of replying.

S-1140 left that as it was, and settled what a landing does meanwhile. From its narrative (`wip/archive/agents/S-1140.md`, Decisions):

> A story whose operator replied on a thread, or overruled a decision, since it came to wait does not land out of the validating lane before `flai serve` has sent it back. An approved acceptance resolves the open threads it finds, so without this wait an overruled story landed.

The send-back also withdraws the story's approval, whether a reply, a decision by the delegate, or an overrule caused it, as the section of `workflow.md` linked above says. The wait is in `workflow.md` § How flai serve runs the lane and in [flai-cli.md](../system/flai-cli.md#the-validating-lane-pass).

Sources: S-1061, T-4513, S-1140.
