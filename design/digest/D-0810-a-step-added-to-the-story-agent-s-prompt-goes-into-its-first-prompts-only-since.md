---
id: D-0810
title: A step added to the story agent's prompt goes into its first prompts only, since a resumed session keeps its first prompt and is not told the workflow again, which harness_test.go holds
kind: decision
sources: [S-1069]
topics: [harness, flai, go, agents]
paths: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/system/workflow-agents.md]
date: 2026-12-29
status: active
absorbed_by: ""
asked_again: []
cited: [T-4224, T-4227, T-4264, T-4687, T-4800]
---

# D-0810 A step added to the story agent's prompt goes into its first prompts only, since a resumed session keeps its first prompt and is not told the workflow again, which harness_test.go holds

S-1069 had every story agent's prompt ask for the verifier's review before the move to review ([ADR-0405](../adrs/0405-before-every-move-to-review-a-story-s-agent-has-its-verifier-review-the-diff-at.md)). The verifier counted the prompt's criterion as met only in part, because the prompts that resume a session do not ask for the review. The story's agent kept them as they were. From its narrative (`wip/archive/agents/S-1069.md`, Decisions):

```text
Kept as is: TestThePromptHandsNoisyWorkToSubAgents and
TestThePromptAsksForTheCloseOutJobAndWaitsForVerified hold that a resumed
session, which keeps its first prompt, is not told the workflow again. Every
first prompt of a story agent, on the host and in a container, asks for the
review, which TestEveryStoryAgentsPromptAsksForTheVerifiersReviewBeforeReview
proves.
```

In `flai/internal/harness/harness_test.go`, the map `storyStarts` lists the starts that get the whole workflow: new, restarted, automatically restarted, sent back in a new session, begun by hand, and started after a wait. The resumed ones are an answered thread, a message, and a send-back that resumes the session.

So a story that adds a step to the prompt tests it over `storyStarts`, on the host and in a container, and does not repeat it in the resumed prompts. A session resumed across an upgrade therefore still holds the first prompt of the flai that started it.

The orchestrator told the operator of this on TH-1704 as "not a blocker", and the operator accepted the story.

Source: S-1069.
