---
id: D-0722
title: "A test of an agent start refused for a harness flai cannot start writes the story's agent with repo.Save, past the save check, since every save and flai check now refuse such a harness; a test that needs only another harness uses opencode"
kind: decision
sources: [S-0918, T-3818, S-0944]
topics: [flai, go, testing, harness]
paths: [flai/internal/serve/agents_test.go, flai/internal/serve/default_agent_test.go, flai/cmd/agent_test.go, flai/internal/mcpserver/items_write_test.go, flai/internal/manifest/agent.go, design/adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0722 A test of an agent start refused for a harness flai cannot start writes the story's agent with repo.Save, past the save check, since every save and flai check now refuse such a harness; a test that needs only another harness uses opencode

S-0918 made every save of an agent refuse a harness flai cannot start, naming the ones it can (`claude-code`, `command`, `container`, `opencode`, or the reserved `none`), in `flai/internal/manifest/agent.go`. `harness.For` still refuses such a harness at the start, and tests that check that start-time refusal had saved an unknown harness through the checked write on purpose. They now fail at the save.

S-0918's narrative records how T-3818 changed them:

```text
those that test a start-time refusal now write the story's agent with repo.Save, past the check (agentLab.readyOn); those that used codex only as another harness use opencode.
```

So a new test of the start-time refusal makes its story with `agentLab.readyOn` in `flai/internal/serve/agents_test.go`, or writes the item with `repo.Save` itself, rather than through a checked write or `flai edit`. A test that needs only a second harness names `opencode`, which flai can start. D-0516 is the earlier rule for a `flai/cmd` test that expects a start refused: it names harness `command` with no command set.

## Since S-0944

S-0944 changed the save check this entry rests on. Under [ADR-0372](../adrs/0372-an-agent-names-a-project-harness-by-its-name-an-adapter-type-still-resolving.md) an agent's `harness` names one of the project's harnesses, and the ADR says:

> The manifest checks only the name's shape. A save of an agent no longer refuses a name that is not an adapter type, since which names a project has is the host's. `flai check` warns `agent.harness` of an agent whose harness the host does not list for the project and that is not an adapter type.

So a save, `flai edit`, and `flai check --strict` no longer refuse a well-shaped name the host does not list, such as `no-such-harness`; the start still refuses it. `validate` in `flai/internal/manifest/agent.go` refuses only a name of the wrong shape: empty of characters, too long, with a control character, a leading or trailing space, or a leading `-`. A test still needs `agentLab.readyOn` or `repo.Save` for such a malformed name, and `readyOn` remains the helper that makes a story and moves it to ready in one step. ADR-0372 also has the check warn, not error, on an unlisted name, because CI and other hosts do not list the operator's harnesses.

Sources: S-0918 (`wip/archive/agents/S-0918.md` § Decisions), T-3818, S-0944 (`wip/archive/agents/S-0944.md` § Decisions), ADR-0372 § 1.
