---
id: D-0758
title: "A story's agent cannot check by hand a behaviour that needs a host setting, since flai guard refuses it flai config set and flai serve import add even on a throwaway configuration; Go tests that build the configuration check it"
kind: decision
sources: [S-0973]
topics: [testing, flai, go, configuration]
paths: [flai/internal/guard/hostconfig.go, flai/cmd/assistant_test.go, flai/cmd/guard_test.go]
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

Source: S-0973.
