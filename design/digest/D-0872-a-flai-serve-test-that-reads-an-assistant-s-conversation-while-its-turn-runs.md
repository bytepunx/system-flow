---
id: D-0872
title: A flai serve test that reads an assistant's conversation while its turn runs waits until the turn is recorded, since flai records the run and then the turn only after the stub agent has started
kind: cause
sources: [S-1235, I-0642, T-4958]
topics: [testing, flai, go, code]
paths: [flai/internal/serve/assistant_test.go, flai/internal/serve/assistant.go]
date: 2027-01-02
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0872 A flai serve test that reads an assistant's conversation while its turn runs waits until the turn is recorded, since flai records the run and then the turn only after the stub agent has started

`TestARunningTurnIsFoundByItsCredential` in `flai/internal/serve/assistant_test.go` waited only until the stub agent had written its file, then read the conversation. It failed in the release run of flai 1.144.2 on GitHub, and passed here.

`assistantStarter.Run` in `flai/internal/serve/assistant.go` starts the process first, then records the run, then marks the conversation's turn (T-4958). The stub's file can be there before either record, so a slow machine reads too early.

S-1235 changed the test alone. It uses the package's `waitFor` until the conversation's turn is set, and then makes its checks. The turn is the later of the two records, so one wait covers both. A pause put before that record made the old test fail, which confirmed the cause (I-0642).

Sources: S-1235 (`wip/archive/agents/S-1235.md`), T-4958, I-0642.
