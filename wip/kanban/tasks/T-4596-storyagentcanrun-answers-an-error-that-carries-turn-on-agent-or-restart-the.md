---
id: T-4596
type: task
nature: remediation
title: StoryAgentCanRun answers an error that carries Turn on agent or Restart the agent, and the operator-text guard reads such reasons
status: done
parent: S-1073
owner: alex
created: 2026-12-28T23:48:49Z
updated: 2026-12-29T22:27:58Z
transitions:
  - to: ready
    at: 2026-12-29T22:00:31Z
    by: agent-S-1073
  - to: in-progress
    at: 2026-12-29T22:00:31Z
    by: agent-S-1073
  - to: done
    at: 2026-12-29T22:27:58Z
    by: agent-S-1073
stream: S-1073
tags: [cli]
touches: [flai/internal/serve/resolvejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, flai/cmd/accept_stop.go, flai/cmd/root.go, flai/cmd/accept_conflict_test.go]
usage:
  source: log
  seconds: 1647
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 462
      output: 16069
      cache_read: 3559959
      cache_write: 157903
      cost: 2.2984
    - model: claude-sonnet-5-6
      input: 19
      output: 9432
      cache_read: 616571
      cache_write: 109758
      cost: 0.4304
---
# T-4596 StoryAgentCanRun answers an error that carries Turn on agent or Restart the agent, and the operator-text guard reads such reasons

## Work

`StoryAgentCanRun` in `flai/internal/serve/resolvejob.go` answers `(bool, string)`. Two of its reasons name a command to type, `flai serve enable agent` and `flai serve agent restart`, and a string cannot carry an action.

- Write the failing test first. In `operator_text_test.go`, have the guard read every literal of a function whose name ends in `CanRun` as operator text, and say so in the file's comment. It then fails on the two strings.
- `StoryAgentCanRun` answers an error: nil when flai serve can start the agent.
- The agent host action off is `hostActionOff("the agent host action", hostapi.ActionAgent)`, as `Start` and `Restart` give it. It carries **Turn on agent**.
- A stopped agent is a refusal that carries `actions.RestartAgent(story)`. Its words say that the operator stopped the agent and name the button by its label, with no command.
- Hand on whole the error `refuseHarness` gives, with any action it carries.
- The other reasons keep their words. `flai serve start`, `flai host start`, and `flai serve project add` are rows of the operators guide's shell list, so they carry no action.
- Change `verifyPass.agentCan` and `agentCanRun` in serve, and `app.agentCan` and `storyAgentCanRun` in `flai/cmd`, to the same answer, with their comments and the tests that stub them. The callers log the error's words, as they log the reason today.

`MergerCanRun` keeps its answer: its words name only commands of the shell list, which the widened guard confirms.

It waits for nothing in this story. Check `actions.RestartAgent` and `hostActionOff` as S-1056 landed them before you start.

## Done when

- `TestAgentFallbackStoryAgentCanRunNamesWhatStopsIt` finds `settings.action` for `agent` on the error for the action off, and `agent.restart` with the story's ID on the one for a stopped agent. Neither names a flai command.
- The same test finds no action on the error for no flai serve, for a project it does not serve, and for `agent.enabled` false, and nil when the agent can run.
- The guard's fixture has a `CanRun` function that names a command with no action, which the guard reports, and a twin that carries one, which passes.
- The guard passes on the tree, and no entry was added to `notForTheOperator` for `StoryAgentCanRun` or `MergerCanRun`.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1073.
