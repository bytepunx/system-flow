---
id: T-4901
type: task
nature: feature
title: The design, the guides, and the conventions say that the delegate may waive, answer a permission prompt, and agree to an acceptance, and how to keep each for the operator
status: backlog
parent: S-1137
owner: alex
created: 2027-01-01T02:11:28Z
updated: 2027-01-01T02:11:28Z
transitions: []
stream: S-1137
tags: [cli, template]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, design/system/workflow.md, design/system/agent-adapters.md, docs/users/flai.md, docs/users/conventions.md, docs/operators/index.md, template/CHANGELOG.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md]
after: [T-4895, T-4899, T-4900]
---
# T-4901 The design, the guides, and the conventions say that the delegate may waive, answer a permission prompt, and agree to an acceptance, and how to keep each for the operator

## Work

Describe what was built, in the present tense. It waits for the other tasks, since it says what they turned out to do.

- **The strategic agents' design.** In the delegate's subsection "What the delegate decides", write the waiver, the prompt, and the agreement in place of the decision that stands there. Under the orchestrator's "Accepting a story", say how it asks and what it does with the answer. The table of blockers there says "no protected path": correct it.
- **The CLI's design.** The new forms and flags, the request among a thread's fields, the thread on a waiver, the agreement's package in the tree of packages, the preview's new field, and the hold-and-ask, which takes a decision.
- **The workflow's design.** "A criterion the operator waives" says that the operator alone waives. Say that the delegate may, for them. The same for the row on who moves review to done.
- **The harness adapters' design.** Who answers a permission prompt.
- **The guide to flai.** "Writes to protected paths", "Accept and release", "Waiving a criterion", and the table of the orchestrator's blockers each say that only you decide. Say when the delegate does, and how to keep it: turn the class or the host action off. Say there that with auto-approve on no one is asked about a write, and that the agreement is then the one check before the merge.
- **The operator's guide.** In the delegate's section, the three new decisions, where each shows, and what stays yours: the workflow file, and anything that defines the delegate.
- **The guide to the conventions.** "Waived by you".
- **The conventions**, here and in the template, above the marker. Where `work-management.md` and `delegation.md` say a criterion is waived by the operator, say "by the operator, or by the delegate for them" once where the rule is made, and leave the rest short. In `strategic-agents.md`, the orchestrator's steps for accepting gain the request, and the sentence on the only thread it opens on a story in review names it.
- **The template's changelog**, under `Unreleased`: the changed role files and conventions, and the flai release they need.

Link to ADR-0433 rather than repeat its reasons. Search the folders above for "only the operator", "the operator alone", and "you alone" beside a waiver, a protected path, and a permission prompt, and correct each that is no longer true.

## Done when

- Each document says what flai does, checked against the commands' own output.
- The operator's guide tells how to keep each of the three for oneself, and following it does so.
- The conventions here and in the template have the same new words above the marker.
- No document says any longer that only the operator waives, answers a prompt, or accepts a story that changes a protected path, but where it speaks of the delegate or the class being off.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
