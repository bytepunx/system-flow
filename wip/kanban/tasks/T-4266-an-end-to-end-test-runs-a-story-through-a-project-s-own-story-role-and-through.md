---
id: T-4266
type: task
nature: feature
title: An end-to-end test runs a story through a project's own story role and through the baseline
status: backlog
parent: S-1007
owner: alex
created: 2026-12-17T21:14:45Z
updated: 2026-12-29T23:21:31Z
transitions: []
stream: S-1007
tags: [cli]
touches: [flai/internal/serve/story_role_e2e_test.go]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 41
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 6
          output: 74
          cache_read: 321844
          cache_write: 30236
          cost: 0.4465
        - model: claude-sonnet-5-6
          input: 3
          output: 5
          cache_read: 207849
          cache_write: 27381
          cost: 0.1268
---
# T-4266 An end-to-end test runs a story through a project's own story role and through the baseline

## Work

Write `story_role_e2e_test.go`: a project with its own `story.md` and sub-agent role files, a story started through the launcher with a stub harness that records its request. Check the prompt text, the sub-agents passed, a grant the guard allows, a trigger left out that starts nothing, and a loop step left out that `task_done` skips. Run it again with no files and find today's. Waits for no task.

## Done when

- The test passes both ways in the integration tier, and skips under `-short`, since it builds flai.
- The call the project's `story.md` grants is refused without the file, the event it leaves out starts the agent without the file, and the step it leaves out runs without the file.

## Notes

Added by planner-S-1007 on 2026-12-29, from the code at `ba366f8ac` and the plans of S-1001 to S-1005. The Done when was changed the same day, as agreed on TH-1728.

- **Run the built flai for the guard and the task loop.** The hook loads a session's role file in `guardRole` in `flai/cmd/guard.go`, which this package cannot call, since `flai/cmd` imports `serve`. A test that gives `guard.Guard` a role file itself would skip the load it is there to show. `buildFlai` in `gateway_test.go` builds flai, `flai guard` takes the hook's JSON on its standard input, and `flai task done --json` closes a task. `suites_e2e_test.go` shows the skip under `-short`.
- **Commit the role files on main before the story starts.** S-1002 and S-1004 plan to read them as the main branch has them, with git, once S-0997's ADR settles it. A file only written to the checkout would then be ignored.
- **The stub:** `providerLab` in `agents_test.go` runs `claude-code` with the stub as its program, so `--agents` and the prompt reach the stub's recorded arguments. The harness `command` passes no sub-agents.
- **The project:** the guard and `flai task done` need a git repository, a worktree, and a task in progress, which `newAgentLab` does not make. `newSuitesE2EProject` shows how to make them through the built flai.
- **Compare, do not copy.** Take the baseline's prompt from what S-0998's golden files or the baseline's own render give, not from text written into this test, since S-1006 may move some of that text.
- **For the trigger left out,** wait for a look that saw the event, so that the test does not pass because nothing had been read yet.
