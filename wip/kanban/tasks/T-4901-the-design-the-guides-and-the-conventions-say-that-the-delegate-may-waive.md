---
id: T-4901
type: task
nature: feature
title: The design, the guides, and the conventions say that the delegate may waive, answer a permission prompt, and agree to an acceptance, and how to keep each for the operator
status: done
parent: S-1137
owner: alex
created: 2027-01-01T02:11:28Z
updated: 2027-01-01T18:00:18Z
transitions:
  - to: ready
    at: 2027-01-01T17:54:59Z
    by: agent-S-1137
  - to: in-progress
    at: 2027-01-01T17:54:59Z
    by: agent-S-1137
  - to: done
    at: 2027-01-01T18:00:17Z
    by: agent-S-1137
stream: S-1137
tags: [cli, template]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, design/system/workflow.md, design/system/agent-adapters.md, design/system/project-manifest.md, docs/users/flai.md, docs/users/conventions.md, docs/operators/index.md, template/CHANGELOG.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, design/system/agent-context.md, design/system/work-hierarchy.md, docs/operators/runbooks/change-the-board.md, docs/users/flai-reference.md, flai/cmd/accept.go, flai/cmd/criteria.go, flai/cmd/queue.go, flai/internal/mcpserver/accept.go, flai/internal/mcpserver/queue.go, flai/internal/preview/orchestrator.go]
after: [T-4895, T-4899, T-4900]
usage:
  source: log
  seconds: 318
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 35
      output: 33145
      cache_read: 6071573
      cache_write: 219348
      cost: 3.2843
---
# T-4901 The design, the guides, and the conventions say that the delegate may waive, answer a permission prompt, and agree to an acceptance, and how to keep each for the operator

## Work

Describe what was built, in the present tense. It waits for the other tasks, since it says what they turned out to do.

- **The strategic agents' design.** In the delegate's subsection "What the delegate decides", write the waiver, the prompt, and the agreement in place of the decision that stands there. Under the orchestrator's "Accepting a story", say how it asks and what it does with the answer. The table of blockers there says "no protected path": correct it. Under "What stays the operator's", say that they alone accept a story whose branch changes the delegate's settings, and why `system-flow.yaml` needs a rule of its own for it. Name TH-1835 as where they decided it.
- **The CLI's design.** The new forms and flags, the request among a thread's fields, the thread on a waiver, the agreement's package in the tree of packages, the preview's two new fields, the blocker `delegate_settings` with what counts as a change of the settings, and the hold-and-ask, which takes a decision.
- **The workflow's design.** "A criterion the operator waives" says that the operator alone waives. Say that the delegate may, for them. The same for the row on who moves review to done. Where it says who approves a story that changes the workflow file, add one that changes the delegate's settings.
- **The manifest's design.** Where it describes `roles.delegate`, one sentence: the operator alone accepts a story whose branch changes it.
- **The harness adapters' design.** Who answers a permission prompt.
- **The guide to flai.** "Writes to protected paths", "Accept and release", "Waiving a criterion", and the table of the orchestrator's blockers each say that only you decide. Say when the delegate does, and how to keep it: turn the class or the host action off. Say there that with auto-approve on no one is asked about a write, and that the agreement is then the one check before the merge. Add the rule on the delegate's settings beside the one on the workflow file, and `delegate_settings` to the table.
- **The operator's guide.** In the delegate's section, the three new decisions, where each shows, and what stays yours: the workflow file, anything that defines the delegate, and its settings. Say that you change those on its settings page, and that a story which changes them waits for you.
- **The guide to the conventions.** "Waived by you".
- **The conventions**, here and in the template, above the marker. Where `work-management.md` and `delegation.md` say a criterion is waived by the operator, say "by the operator, or by the delegate for them" once where the rule is made, and leave the rest short. In `strategic-agents.md`, the orchestrator's steps for accepting gain the request, and the sentence on the only thread it opens on a story in review names it.
- **The template's changelog**, under `Unreleased`: the changed role files and conventions, and the flai release they need.

Link to ADR-0433 rather than repeat its reasons. Search the folders above for "only the operator", "the operator alone", and "you alone" beside a waiver, a protected path, and a permission prompt, and correct each that is no longer true.

## Done when

- Each document says what flai does, checked against the commands' own output.
- The operator's guide tells how to keep each of the three for oneself, and following it does so.
- Each document that lists what only the operator accepts names the delegate's settings. The guide to flai says that a story which changes only other settings of `system-flow.yaml` is not held by this rule.
- The conventions here and in the template have the same new words above the marker.
- No document says any longer that only the operator waives, answers a prompt, or accepts a story that changes a protected path, but where it speaks of the delegate or the class being off.
- `flai check --strict` and the markdown lint pass on the paths.

## Notes
