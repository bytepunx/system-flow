---
id: T-5029
type: task
nature: remediation
title: The design index, the flai CLI and dashboard designs, and the flai guide say which built-in roles each list is about, and a test holds them to the code's lists
status: backlog
parent: S-1163
owner: alex
created: 2027-01-02T11:45:01Z
updated: 2027-01-02T11:45:01Z
transitions: []
stream: S-1163
tags: [docs]
touches: [design/system/README.md, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, flai/internal/roles/role_lists_test.go]
---
# T-5029 The design index, the flai CLI and dashboard designs, and the flai guide say which built-in roles each list is about, and a test holds them to the code's lists

## Work

It waits for no task. Find each sentence by its words, since the lines I-0595 gives have moved.

- `design/system/README.md`, the row for `strategic-agents.md`. It names three roles. Name all seven.
- `design/system/flai-cli.md` and `design/system/flaiover-dashboard.md`, on `settings.get`. Both say that `roles` has an entry for each role a role file defines "other than the four built-in ones". `DefinedRoleSettings` in `flai/internal/hostapi/settings.go` leaves out the five whose settings have a block of their own in `system-flow.yaml`: the planner, the orchestrator, the analyzer, the curator, and the assistant. The merger and the delegate are in `roles`.
- `design/system/flai-cli.md`, the row for the event `agent` and the paragraph "What sets it" on the budget. Both leave out the assistant and the merger. Check both against `flai/internal/serve/agent_events.go` and `budgetEnd`. In the row for `flai prime`, check the sentence on "the four built-in verbs" against `flai/internal/context/strategic.go`, which adds the delegate's.
- `docs/users/flai.md`:
  - "In this release flai still decides from its own code when each of the four agents starts" is no longer true. The `trigger` of each role's file decides (ADR-0250).
  - The sentence on `flai guard` that begins "This holds the four agents above" leaves out the assistant and the merger.
  - The two lists under the harnesses, of who names one and of who is started on its harness's provider, leave out the assistant and the merger.
  - The sentence on `roles.planner.agent` and the like leaves out `assistant.agent`.
  - The heading "The planner, the orchestrator, and the analyzer" stands over a table that holds the curator too, and a paragraph on the delegate. Name it for what its section covers, and change the three links to its anchor in the same file.

I-0595 also cites the paragraph of the same guide on what flai refuses to start, which names `flai plan`, `flai analyze`, `flai curate`, and the `orchestrate` action as what starts a built-in role. Say there how the assistant, the merger, and the delegate start.

Where a sentence holds for every built-in role, say "every built-in role" and link to the section that lists them, so that the next role changes one list.

Write `flai/internal/roles/role_lists_test.go` with one table: a document, the words that open the part, and the roles the part must name. Take the roles from `Baseline`, leaving out a role that works a story, and for `settings.get` and the `roles.<name>.agent` errors filter them with `manifest.BuiltinRole`. Use `unnamed` from `baseline_test.go`. Keep one row to a line, so that the next task adds its own.

## Done when

- [ ] Each sentence above says what the code does, checked against the function it describes.
- [ ] The test fails on the documents as they were before this task, and passes on the new text.
- [ ] The test covers these failure cases: a part that leaves out one role is reported with the document and the role, and a document that is missing, or whose part is no longer found, is an error, not a pass.
- [ ] No link to the old heading's anchor is left in `docs/users/flai.md`.
- [ ] `flai test` passes on the changed paths.

## Notes
