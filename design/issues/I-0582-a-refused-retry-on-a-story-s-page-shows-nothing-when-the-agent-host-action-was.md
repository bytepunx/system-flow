---
id: I-0582
title: A refused Retry on a story's page shows nothing when the agent host action was turned off after the page loaded
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-29T23:00:36Z
last_reported: 2026-12-29T23:00:36Z
updated: 2027-01-02T12:43:16Z
---

# I-0582 A refused Retry on a story's page shows nothing when the agent host action was turned off after the page loaded

## Description
A refused Retry on a story's page shows nothing when the agent host action was turned off after the page loaded

## Instances

### 2026-12-29T23:00:36Z
Story: S-1071.
Found by the review of S-1071's diff, by reading the code, and there before that story. On the page of a story whose agent failed, the operator turns the agent host action off elsewhere and presses Retry. flai refuses it, and StoryAgent.svelte asks for the agents again, which now answers that the action is off, so the story has no activity to show. The section drawn without an activity shows only where the page offers Start agent, or for a refused start (`canStart || actError?.action === 'start'`), so the refusal of a restart, its words and its Turn on agent both, goes away with the Agent section. Showing that section for any refusal would keep it.

## Remediation

Story S-1159 remediates this issue, created from it at 2027-01-02T08:59:18Z.
Closed 2027-01-02T12:43:16Z: Fixed by S-1159: the story page's Agent pane (StoryAgent.svelte) now shows its section for any refusal, a refused Retry's too, so flai's message and its Turn on agent button stay when the agent host action was turned off after the page loaded, and both go once the action is on again. Tests in StoryAgent.svelte.test.ts reproduce it.
