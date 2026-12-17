---
id: D-0758
title: "A story's agent cannot check by hand a behaviour that needs a host setting, since flai guard refuses it flai config set and flai serve import add even on a throwaway configuration; Go tests that build the configuration check it"
kind: decision
sources: [S-0973, S-0975, S-0978]
topics: [testing, flai, go, configuration]
paths: [flai/internal/guard/hostconfig.go, flai/cmd/assistant_test.go, flai/cmd/guard_test.go, scripts/assistant-resume-trial.sh]
date: 2026-12-16
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0758 A story's agent cannot check by hand a behaviour that needs a host setting, since flai guard refuses it flai config set and flai serve import add even on a throwaway configuration; Go tests that build the configuration check it

S-0973 let the operator's assistant clone and import a repository below one of the host's import folders, `import_roots` in the host configuration. To try it by hand, its agent needed a configuration with an import folder in it. The guard refused the commands that write one, though the file was a throwaway. From its Decisions (`wip/archive/agents/S-0973.md`):

```text
Checked with Go tests, not by hand, that a clone and an import end in a served project: the guard refuses me `flai serve import add` and `flai config set` even on a throwaway configuration.
```

[ADR-0220](../adrs/0220-flai-guard-refuses-every-sub-agent-and-every-session-flai-serve-started-the.md) refuses each command that writes the host configuration, in any form, to every session flai serve started. It does not say that this covers a scratch file too, or what an agent does instead.

S-0973 covered the path in links, one test for each:

- `TestAssistantSendRunsATurnAndPrintsItsReply` takes an import folder from the configuration to the turn's environment.
- `TestGuardHoldsTheAssistantToItsPermissions` takes it from there to the guard.
- `TestImportWithAHostRegistersTheProject` and `TestServeServesTheProjectsBelowTheImportRoots` cover `flai import --yes` and serving.

The orchestrator accepted the story on that evidence. So a story whose criterion rests on a host setting plans Go tests for it, not a hand check. D-0651 is the related case of a flai serve job, which the installed flai runs.

S-0975 did check such a behaviour live, through a script its story delivered. `scripts/assistant-resume-trial.sh flai` points `FLAI_CONFIG` at a configuration of its own below `bin/`, turns the `assistant` host action on there, and sends messages through `flai assistant send`, with paid calls to claude-code. Its question was what claude-code itself does with a resumed session, which a Go test cannot show. From its Decisions (`wip/archive/agents/S-0975.md`): the trial "runs a project, configuration, and HTTP MCP server of its own below `bin/`", apart from the flai serve the operator runs. The story was accepted with it. ADR-0220 does not rule on such a script, and it is no way past a refusal: Go tests stay the first choice.

S-0978 met the limit for a live assistant turn, which the guard refuses a story's agent whatever the configuration (`Guard.converses`, [ADR-0380](../adrs/0380-the-operator-s-assistant-acts-for-the-operator-through-flai-each-action-that.md) § 4). It checked its change to the assistant without one, and the story was accepted on that. From its Decisions (`wip/archive/agents/S-0978.md`):

```text
No live assistant turn with a model was tried: flai guard refuses a story's agent `flai assistant`. The commands, the guard's answers, and the role files' step are covered by tests, and the built binary was run by hand for `flai issue list --upstream` and two of the guard's refusals.
```

So the agent runs by hand what the guard allows it, a read and the refusals, covers the rest with Go tests, and says in its narrative what was not tried.

Sources: S-0973, S-0975, S-0978.
