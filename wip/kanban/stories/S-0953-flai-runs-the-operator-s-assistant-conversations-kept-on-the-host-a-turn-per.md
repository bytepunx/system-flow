---
id: S-0953
type: story
nature: feature
title: "flai runs the operator's assistant: conversations kept on the host, a turn per message on the assistant's harness, and the project's prompt added to the baseline"
status: in-progress
parent: E-0038
owner: alex
created: 2026-12-11T19:10:56Z
updated: 2026-12-12T22:58:02Z
transitions:
  - to: ready
    at: 2026-12-12T19:09:59Z
    by: alex
  - to: in-progress
    at: 2026-12-12T22:51:38Z
    by: agent-S-0953
tags: [cli]
topics: [agents, assistant, harness]
touches: [flai/internal/assistant/assistant.go, flai/internal/assistant/assistant_test.go, flai/internal/assistant/store.go, flai/internal/assistant/store_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/cmd/assistant.go, flai/cmd/assistant_test.go, flai/internal/roles/baseline/assistant.md, flai/internal/roles/roles.go, flai/internal/roles/roles_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/manifest/manifest_roles.go, template/root/design/workflows/roles/assistant.md, design/workflows/roles/assistant.md, design/system/strategic-agents.md, docs/users/flai.md, docs/users/flai-reference.md, docs/operators/settings.md, design/adrs/0373-the-operator-s-assistant-is-a-built-in-role-behind-the-assistant-host-action.md, design/adrs/README.md]
after: [S-0944]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 349
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-12
      ceremony: 1
      work: 19
  subagents:
    - type: explorer
      runs: 2
      calls: 44
      cost: 0.2725
      last: 2026-12-12T22:52:57Z
  models:
    - model: claude-haiku-5-5
      input: 88
      output: 367
      cache_read: 3611839
      cache_write: 228627
      cost: 0.2725
    - model: claude-opus-5-5
      input: 44
      output: 268
      cache_read: 3665603
      cache_write: 272092
      cost: 1.5791
  strategic:
    - kind: orchestrator
      seconds: 42
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 15
          output: 84
          cache_read: 520736
          cache_write: 70284
          cost: 0.2074
cost_of_delay:
  value: 57.86
  by: system-flow
  at: 2026-12-12T07:33:21Z
forecast:
  duration: 53m
  delivery: 2026-12-12T23:59:00Z
  basis: "Its own forecast of 53m; 2nd in the pull order with an in-progress limit of 2, behind S-0948, S-0949 and S-0954."
  by: flai
  at: 2026-12-12T22:15:03Z
finalized:
  by: alex
  at: 2026-12-12T19:09:57Z
---
# S-0953 flai runs the operator's assistant: conversations kept on the host, a turn per message on the assistant's harness, and the project's prompt added to the baseline

## Goal

The operator sometimes wants a Claude Code or Claude Desktop session wired to a project's MCP server, to ask about the project or to talk an idea through before it is a project, an epic, or a story. Today that means starting a session by hand with `flai mcp token`. Make it an agent flai runs: the assistant, a role with a baseline definition that says how it works, to which the project's own prompt is added below the role file's marker. Each conversation is kept on the host with its messages in order. Each message the operator sends runs one turn of the assistant on its harness and model, resuming the conversation's session, through the project's MCP server with the operator's permissions.

## Acceptance criteria

- [ ] An ADR records the assistant: its role file and how the project's prompt is added to the baseline, where conversations are kept and who can read them, the credential and permissions its runs get, and the host action it runs behind.
- [ ] The assistant's baseline role file ships with flai and the template, says how the assistant works, and the text below its marker in `design/workflows/roles/assistant.md` is added to its prompt.
- [ ] The assistant is one of the project's agents, with a harness, a model, options, and `enabled` set through `flai manifest set`, listed with the others and counted in its harness's `used_by`.
- [ ] A conversation is kept in `flai serve`'s state folder for the project, outside the repository and outside every container's mounts, with each message's author, text, and time, the harness session it resumes, and when the operator last read it, and a deleted conversation is gone from the host.
- [ ] Each message the operator sends starts one turn on the assistant's harness and model, resuming the conversation's session, under a per-run MCP credential that acts with the operator's permissions; one turn per conversation runs at a time, and a message sent while one runs waits for it.
- [ ] `flai assistant list`, `show`, `send`, and `delete` work a conversation from a shell, and refuse while the assistant is disabled or its host action is off, saying which.
- [ ] `design/system/strategic-agents.md` has a section on the assistant, and `docs/users/flai.md` and `docs/operators/settings.md` describe its commands and settings.

## Tasks
- T-4027 Write the ADR for the operator's assistant: its role file, its conversations, its permissions, and its host action
- T-4028 Ship the assistant's baseline role file, load it as a built-in role behind the assistant host action, and give it an agent block
- T-4029 Keep the assistant's conversations in flai serve's state folder per project, with their messages, session, and read mark
- T-4031 Run one assistant turn per message on its harness and model, resuming the conversation's session, with the operator's permissions
- T-4035 Add flai assistant list, show, send, and delete
- T-4032 Describe the assistant in the strategic agents design, the user guide, the command reference, and the settings index
- T-4060 Start the assistant on its harness as role assist: the operator's message as its prompt, its session started or resumed, the HTTP MCP server with a per-run credential, and the guard holding it to its role file

## Notes

The host methods and live notices the dashboard needs, and the dashboard's pages, are stories of their own built on this one.

### Planning

Touches, and where each came from:

- `flai/internal/roles/baseline/assistant.md`, `flai/internal/roles/roles.go` and its test: layout. The four built-in roles' baselines and `BuiltinActions` live there (T-4028).
- `flai/internal/manifest/manifest_roles.go`: layout, where the built-in roles' agent blocks are read (T-4028).
- `flai/internal/hostapi/writes_actions.go`: layout, where the host actions such as `curate` are declared (T-4028).
- `template/root/design/workflows/roles/assistant.md`, `design/workflows/roles/assistant.md`: layout, beside the other role files in the template and in this repository (T-4028).
- `flai/internal/assistant/store.go`, `assistant.go`, and their tests: a new package; no conversation store or chat exists in flai today (T-4029, T-4031).
- `flai/internal/serve/assistant.go` and its test, `flai/internal/guard/roles.go` and its test: layout. Runs are started from `flai/internal/serve` and held by role in the guard (T-4031).
- `flai/cmd/assistant.go` and its test: layout, a new command (T-4035).
- `design/system/strategic-agents.md`, `docs/users/flai.md`, `docs/users/flai-reference.md`, `docs/operators/settings.md`: the criteria name them, and the reference is regenerated for the new command (T-4032). `design/adrs/README.md`: the ADR index (T-4027).
- Left out: the hub documents `flai touches suggest` ranks first (`design/system/flai-cli.md`, `docs/operators/index.md`, `design/system/workflow.md`, `template/CHANGELOG.md`).

`after`: S-0944. The assistant's agent block names a harness by name and carries `enabled`, and it joins the agents `used_by` counts, which S-0944 defines.

Figures:

- Forecast 53m, its delivery kept current by flai serve with the pull order: `flai forecast` as given on 2026-12-12, 116 s per unit of size over 167 done feature stories on claude-opus-5-5 in the large band, times size 27. Kept: a new package and command weigh more than the median, and its tasks run in four layers with two pairs in parallel, which weighs the other way; no measurement says by how much.
- Cost of delay 57.86 USD a week: `flai cod`, the 53m share of E-0038's 500 USD a week penalty over 7h38m forecast for its 10 open stories without inputs, recomputed on 2026-12-12 after S-0952 was cancelled (the operator deferred the testing and close-out agents on TH-1464). Kept as computed.
