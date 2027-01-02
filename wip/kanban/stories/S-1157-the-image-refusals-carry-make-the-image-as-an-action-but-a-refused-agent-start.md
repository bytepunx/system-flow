---
id: S-1157
type: story
nature: improvement
title: The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it
status: backlog
owner: alex
created: 2027-01-02T08:59:15Z
updated: 2027-01-02T11:16:00Z
transitions: []
tags: []
touches: [flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/hostapi/resolve_status.go, flai/internal/hostapi/resolve_status_test.go, flai/internal/checksstate/checksstate.go, flai/internal/checksstate/checksstate_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_requests_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go, flai/cmd/checks.go, flai/cmd/checks_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/start_test.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/assistant/assistant.go, flai/internal/assistant/store.go, flai/internal/assistant/assistant_test.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/routes/activity/+page.svelte, flaiover/src/routes/activity/activity.svelte.test.ts, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, flaiover/src/lib/assistant.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/components/flaiover/src/lib/components/AssistantChat.examples.json, design/system/flai-cli.md, design/system/strategic-agents.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md, design/issues/summary.md, flai/internal/kluster/request.go]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 8m
    by: flai
    at: 2027-01-02T08:59:15Z
---
# S-1157 The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it

## Goal

This story remediates [I-0530](../../../design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md), "The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0530 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0530 is closed with `flai issue close I-0530 --reason` saying what fixed it

## Tasks
- T-5010 A close-out, rebase and resolve, or state job that could not run records why and the actions its error carries, its thread carries them, and resolve.status serves them
- T-5011 A checks run whose check could not start records why and the actions its error carries, its thread and its job carry them, and checks.status serves them
- T-5012 A strategic agent's failed start and an assistant's turn that could not start record the actions their error carries, and agent.status and assistant.get serve them
- T-5013 The review page says why a close-out, a job, or a check could not run, and draws the steps that clear it as buttons

## Notes

Cost of delay inputs set by flai from I-0530. time_lost_per_cycle 8m: 10m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-12-24T06:55:35Z, 9.1 days before this story).
