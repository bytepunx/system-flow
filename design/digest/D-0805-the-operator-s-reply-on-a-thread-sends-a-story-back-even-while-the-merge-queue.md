---
id: D-0805
title: "The operator's reply on a thread sends a story back even while the merge queue holds it or a validating lane job runs on it; S-1061 left it so, since no simple signal says either and the reply asks for the agent's work"
kind: decision
sources: [S-1061, T-4513]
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

Source: S-1061, T-4513.
