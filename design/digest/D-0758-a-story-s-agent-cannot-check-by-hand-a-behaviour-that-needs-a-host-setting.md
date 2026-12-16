---
id: D-0758
title: "A story's agent cannot check by hand a behaviour that needs a host setting, since flai guard refuses it flai config set and flai serve import add even on a throwaway configuration; Go tests that build the configuration check it"
kind: decision
sources: [S-0973, S-0975]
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

Sources: S-0973, S-0975.
