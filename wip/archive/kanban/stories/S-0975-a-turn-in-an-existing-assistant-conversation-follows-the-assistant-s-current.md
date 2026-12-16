---
id: S-0975
type: story
nature: remediation
title: A turn in an existing assistant conversation follows the assistant's current instructions and permissions, not those its session started with
status: done
owner: alex
created: 2026-12-16T15:18:42Z
updated: 2026-12-16T16:16:59Z
transitions:
  - to: ready
    at: 2026-12-16T15:29:26Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-16T15:29:31Z
    by: agent-S-0975
  - to: review
    at: 2026-12-16T16:15:14Z
    by: agent-S-0975
  - to: done
    at: 2026-12-16T16:16:59Z
    by: orchestrator
tags: [cli]
topics: [assistant]
touches: [flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/harness/adapters.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, scripts/assistant-resume-trial.sh, design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md, design/adrs/0384-every-turn-of-the-operator-s-assistant-resumes-its-conversation-s-session-with.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2751
  priced_by: harness
  turns:
    - day: 2026-12-16
      hand_edits: 2
      work: 51
  models:
    - model: claude-haiku-5-5
      input: 13316
      output: 906
      cache_read: 0
      cache_write: 0
      cost: 0.0118
    - model: claude-opus-5-5
      input: 3911
      output: 60598
      cache_read: 10329988
      cache_write: 549872
      cost: 7.6902
  strategic:
    - kind: planner
      seconds: 617
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 94
          output: 39851
          cache_read: 6944938
          cache_write: 233681
          cost: 0.5247
        - model: claude-opus-5-5
          input: 126
          output: 36723
          cache_read: 10343436
          cache_write: 315505
          cost: 5.2519
    - kind: orchestrator
      seconds: 280
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 66
          output: 457
          cache_read: 2638184
          cache_write: 522994
          cost: 1.1302
        - model: claude-sonnet-5-5
          input: 4
          output: 41
          cache_read: 14341
          cache_write: 35976
          cost: 0.0422
cost_of_delay:
  inputs:
    penalty_per_week: 100
    by: orchestrator
    at: 2026-12-16T15:21:07Z
  value: 100
  by: planner-S-0975
  at: 2026-12-16T15:27:48Z
forecast:
  duration: 1h15m
  delivery: 2026-12-16T16:45:00Z
  basis: "flai forecast's 36m (135 s per unit of size over 118 done remediation stories on claude-opus-5-5, size 16), raised to 1h15m from its 15:30Z start for T-4128's paid claude-code trial, the ADR, and the 1h20m S-0974 spent on the same code."
  by: planner-S-0975
  at: 2026-12-16T15:45:19Z
finalized:
  by: orchestrator
  at: 2026-12-16T15:29:06Z
---
# S-0975 A turn in an existing assistant conversation follows the assistant's current instructions and permissions, not those its session started with

## Goal

Every turn of the operator's assistant follows the role file as it is when the message is sent, and knows which permissions it has for that message, in an old conversation as in a new one. Today a conversation's later turns resume its harness session ([ADR-0373](../../../design/adrs/0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md) § 4), and the assistant goes on by the instructions of the session's first turn. After a `flai upgrade`, or an edit of the project's own text in the role file, it refuses work that its permissions now open.

## Acceptance criteria

- [x] In a conversation whose session started under an older definition of the assistant, the next turn follows the current one: the role file's baseline and the project's additions as they are when the message is sent. This is shown against claude-code itself, not only by the arguments flai starts it with.
- [x] That turn keeps what the conversation said before it: the assistant can answer about an earlier message, and the conversation's file and its dashboard view lose nothing.
- [x] Each turn is told which of the assistant's permissions are on in its settings and which the operator allowed for this message alone, so that it does not report one as missing without trying it. One allowed for an earlier message alone is not told as still allowed.
- [x] A turn whose definition has not changed still resumes the conversation's session as it does today.
- [x] Each harness adapter that can run the assistant either does the same or has its difference written down, an ADR refining ADR-0373 records the decision, and `design/system/strategic-agents.md` and `docs/users/flai.md` say what a conversation does after an upgrade.

## Tasks
- T-4125 Show with a trial against claude-code what a resumed session follows, and choose the fix
- T-4126 Render the assistant's current definition on every turn, in an old session as in a new one
- T-4127 Tell each assistant turn which permissions are on and which this message alone allows
- T-4128 Show the fix against claude-code: a resumed conversation follows the current definition and recalls its earlier message
- T-4129 Record the decision in an ADR refining ADR-0373 and say what a conversation does after an upgrade

## Notes

### What happened

In the authstar project on 2026-12-16, conversation `c-20261216T085148Z-7bfe6b`:

- Its first turn ran at 08:51Z. flai 1.125.0, which carries S-0972, S-0973, and S-0974, was built at 11:29Z.
- The operator sent a second message at 14:57Z and allowed `run_scripts`, `run_commands`, `import_projects`, and `publish_repos` for it. The journal records all four.
- The turn ran one command, `npm view`, and nothing was refused. It answered that its rules did not let it clone or push to another repository, which ADR-0381 and ADR-0383 allow.
- The session's transcript holds the assistant's instructions only as they were on the first turn, with "Never edit a file by hand, commit, accept a story, publish a release". The second turn added the new MCP tool `release_publish` to the session and no new instructions.

That claude-code reuses the first turn's prompt on `--resume`, though flai passes it `--agents` and `--agent` again, is inferred from that transcript. Confirm it with a trial before choosing the fix.

### Ways to fix it

None is chosen here:

- Start a new session when the definition has changed since the session started, and give it the conversation's earlier messages, which flai keeps. What the old session read with its tools is lost.
- Resume, and give the turn the current instructions beside the message. The old ones stay in the session, and the two contradict each other.

Either needs the conversation to record what definition its session started with. The operator's message stays the prompt word for word (ADR-0373 § 1), so what flai adds must be told apart from what the operator wrote.

Written by the assistant at the operator's request. It has no forecast, cost of delay, or tasks yet.

### Planning

Revisited on 2026-12-16 after T-4125. Its trial chose a third way: claude-code keeps the system prompt it recorded on a session's first request, and `--system-prompt-snapshot off` makes a resumed turn render it from what the launch passes. Every turn resumes the conversation's session with that flag, so no definition digest is recorded and no new session is started.

Touches, and where each came from. Every touch is a file, and no folder touch is kept.

- Declared, as the story's agent narrowed them after T-4125: `flai/internal/serve/assistant.go`, `flai/internal/serve/assistant_test.go`, `flai/internal/harness/adapters.go`, `flai/internal/harness/harness.go`, `flai/internal/harness/harness_test.go`, `flai/internal/manifest/manifest_roles.go`, `flai/internal/manifest/manifest_test.go`, `scripts/assistant-resume-trial.sh`, `design/adrs/README.md`, `design/system/strategic-agents.md`, `docs/users/flai.md`. All kept.
- Layout: the `Start` of claude-code in `adapters.go` is where the flag and `--append-system-prompt` go. `AssistantPermissions` in `manifest_roles.go` lists the permissions, and the starter in `serve/assistant.go` reads them when the message is sent.
- Dropped since the first plan: the `flai/internal/assistant` files and `flai/internal/roles/definition.go`, which a recorded digest needed. The role file's three copies stay as they are, since T-4127's note says itself to trust it over what was said before.
- `flai touches suggest` ranked `design/system/flai-cli.md`, `docs/users/flai-reference.md`, the operators' documents, and `design/system/agent-adapters.md`. None is predicted: no command, flag, or setting changes, and T-4129 writes the adapters' difference in `strategic-agents.md` § The assistant. The ADR file is named when `flai adr new` makes it, and `flai task done` widens the touches with it.
- Not predicted: the container and opencode adapters, which refuse the role `assist`. The `command` harness's difference is written down by T-4129 (D-0755), not changed.

Tasks: T-4128 was rewritten for the fix chosen. It no longer checks a digest or a new session, and it checks criterion 3's note as well. T-4126, T-4127, and T-4129 stand as the story's agent rewrote them.

Figures:

- Forecast 1h15m from the story's start at 15:30Z, delivery 2026-12-16T16:45:00Z. `flai forecast` gives 36m: 135 s per unit of size over 118 done remediation stories on claude-opus-5-5, times size 16 (5 criteria, 11 touches). The fix is smaller than first planned, so I lowered my first 1h30m. I kept it above 36m for T-4128's paid trial of several claude-code turns, the ADR, and the 1h20m that S-0974, in the assistant's code, spent in progress.
- Cost of delay 100 USD a week, as `flai cod` gives it from the operator's input of 100 USD a week penalty, which the orchestrator set on TH-1490 under `plan_backlog_stories`. The story has no epic.

No `after`: the story reads no output of an open story. S-0972, S-0973, and S-0974, whose permissions the turn is to be told, are accepted.

### Evidence

On 2026-12-16, `scripts/assistant-resume-trial.sh flai` ran conversations of two messages through `flai assistant send` against Claude Code 2.1.346 on claude-opus-5-5. `changed` edits the project's additions in the role file from ALPHA to BRAVO and turns `publish_repos` on between the messages; `unchanged` changes nothing. The first message alone is allowed `use_kluster` in both. These lines back criteria 1 to 4.

A conversation begun by the installed flai 1.125.0 and gone on with by this story's build, as after an upgrade, 3 of 3 runs the same:

```text
changed-1  passed: follows=BRAVO recalled=yes permissions=publish_repos same-session=yes messages=4
unchanged-1 passed: follows=ALPHA recalled=yes permissions=none same-session=yes messages=4
```

Both messages on this story's build: the same lines, 3 of 3 runs, and once more in an earlier run. Both messages on flai 1.125.0, without the fix, 2 of 2 runs:

```text
changed-1  failed: follows=ALPHA recalled=yes permissions=none same-session=yes messages=4
unchanged-1 passed: follows=ALPHA recalled=yes permissions=none same-session=yes messages=4
```

A turn whose definition and permissions are those of the turn before reads its whole prompt from the cache. One whose differ writes the prompt to the cache again, about 8,000 of 32,000 tokens here, and the conversation after it.

### Accepted by the orchestrator

- Verified: 1cb6de96966f249ce0204462ca2ac0ce3f33257c
- At: 2026-12-16T16:16:59Z

Verdict: pass. S-0975 at 1cb6de96966f249ce0204462ca2ac0ce3f33257c meets all five criteria, and its close-out passed every step at that commit. The live trial against claude-code is recorded in the story's Evidence note and was not run again here.

- 1: flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/internal/serve/assistant_test.go, scripts/assistant-resume-trial.sh
- 2: flai/internal/harness/adapters.go, flai/internal/serve/assistant_test.go, scripts/assistant-resume-trial.sh
- 3: flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go
- 4: flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, scripts/assistant-resume-trial.sh
- 5: design/adrs/0384-every-turn-of-the-operator-s-assistant-resumes-its-conversation-s-session-with.md, design/adrs/README.md, design/system/strategic-agents.md, docs/users/flai.md
