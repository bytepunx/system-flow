---
id: S-1131
type: story
nature: remediation
title: The assistant doesn't have the ability to work on any file under design
status: done
owner: alex
created: 2026-12-31T23:46:32Z
updated: 2027-01-01T03:29:06Z
transitions:
  - to: ready
    at: 2027-01-01T01:42:17Z
    by: alex
  - to: in-progress
    at: 2027-01-01T01:42:26Z
    by: agent-S-1131
  - to: review
    at: 2027-01-01T03:16:22Z
    by: agent-S-1131
  - to: validate
    at: 2027-01-01T03:21:15Z
    by: flai
  - to: done
    at: 2027-01-01T03:29:06Z
    by: orchestrator
blocked:
  - from: 2027-01-01T01:42:27Z
    until: 2027-01-01T01:46:36Z
    reason: awaiting the operator on TH-1825
tags: [flai]
topics: [assistant]
touches: [design/adrs/README.md, flai/internal/docedit/docedit.go, flai/cmd/doc.go, flai/cmd/doc_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/manifest_test.go, flai/internal/manifest/settings.go, flai/cmd/assistant.go, docs/operators/settings.md, docs/users/flai-reference.md, flai/internal/roles/conditions.go, flai/internal/roles/conditions_test.go, flai/internal/roles/baseline_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md, flai/internal/guard/documents.go, flai/internal/guard/documents_test.go, flai/internal/guard/roles.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/internal/guard/assist_test.go, flai/cmd/guard.go, design/system/strategic-agents.md, design/system/project-manifest.md, design/system/flai-cli.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, docs/users/flai.md, template/CHANGELOG.md, design/issues/I-0624-the-assistant-doesn-t-have-the-ability-to-work-on-any-file-under-design.md, design/issues/I-0585-the-assistant-cannot-record-an-adr-even-when-the-operator-asks-it-to-write-the.md, design/issues/summary.md, design/adrs/0434-the-operator-s-assistant-writes-documents-under-the-design-and-docs-folders.md, flai/internal/docedit/create.go, flai/internal/docedit/create_test.go, flai/internal/docedit/file.go, flai/internal/roles/documents_test.go, flai/internal/roles/roles.go, flai/cmd/guard_documents_test.go, flai/internal/hostapi/guardreads_test.go, design/issues/I-0626-flai-guard-ends-a-quote-at-its-first-escaped-quote-so-a-refused-command-behind.md, design/issues/I-0627-flai-guard-passes-xargs-flai-with-no-command-so-a-role-or-a-sub-agent-runs-any.md, flai/internal/docedit/confine.go, flai/internal/guard/commit_test.go, flai/internal/guard/push.go, flai/internal/guard/push_test.go, flai/internal/guard/npm_test.go, flai/internal/guard/update_test.go]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 5643
  priced_by: harness
  turns:
    - day: 2027-01-01
      test_runs: 1
      hand_edits: 2
      work: 65
  subagents:
    - type: claude
      runs: 2
      calls: 26
      cost: 5.3811
      last: 2027-01-01T02:05:53Z
    - type: verifier
      runs: 3
      calls: 41
      cost: 2.2765
      last: 2027-01-01T03:11:06Z
  models:
    - model: claude-opus-5-6
      input: 3920
      output: 195685
      cache_read: 17434430
      cache_write: 1775878
      cost: 18.8846
    - model: claude-sonnet-5-6
      input: 88
      output: 69194
      cache_read: 4389621
      cache_write: 458176
      cost: 2.2765
  strategic:
    - kind: planner
      seconds: 490
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 76
          output: 32886
          cache_read: 12679420
          cache_write: 389091
          cost: 6.3066
    - kind: orchestrator
      seconds: 359
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 318
          cache_read: 1633196
          cache_write: 369840
          cost: 2.5643
        - model: claude-sonnet-5-6
          input: 24
          output: 111
          cache_read: 1433535
          cache_write: 198204
          cost: 0.8652
cost_of_delay:
  inputs:
    penalty_per_week: 100
    by: orchestrator
    at: 2026-12-31T23:57:54Z
  value: 100
  by: planner-S-1131
  at: 2026-12-31T23:58:01Z
forecast:
  duration: 2h16m
  delivery: 2027-01-02T23:55:00Z
  basis: "Its own forecast of 2h16m; 31st in the pull order with an in-progress limit of 2, behind S-1113, S-1014, S-1133, S-0241, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1111, S-1114, S-1115, S-1116, S-1118, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128 and S-1129."
  by: flai
  at: 2027-01-01T00:50:30Z
finalized:
  by: alex
  at: 2027-01-01T01:42:14Z
evidence:
  - criterion: The cause I-0624 describes no longer occurs, with a test that reproduces it where one fits
    commit: 442aaaaed235705ad56473aa2e8873109bac9f2d
    files: [flai/internal/guard/documents.go, flai/internal/guard/documents_test.go, flai/cmd/guard_documents_test.go, flai/internal/docedit/create.go, flai/internal/roles/conditions.go, design/workflows/roles/assistant.md]
    test: "TestTheAssistantSavesADesignDocument reproduces I-0624; flai/cmd/guard_documents_test.go saves a document on main after the guard; close-out S-1131-20270101T031056Z passed"
    by: agent-S-1131
    at: 2027-01-01T03:16:14Z
  - criterion: "I-0624 is closed with `flai issue close I-0624 --reason` saying what fixed it"
    commit: dfb4aad5155add94745dee8922e7442ebc214284
    files: [design/issues/I-0624-the-assistant-doesn-t-have-the-ability-to-work-on-any-file-under-design.md, design/issues/summary.md]
    test: "flai check in close-out S-1131-20270101T031056Z; the issue reads status: closed, with the reason under Remediation"
    by: agent-S-1131
    at: 2027-01-01T03:16:14Z
---
# S-1131 The assistant doesn't have the ability to work on any file under design

## Goal

This story remediates [I-0624](../../../design/issues/I-0624-the-assistant-doesn-t-have-the-ability-to-work-on-any-file-under-design.md), "The assistant doesn't have the ability to work on any file under design". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0624 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0624 is closed with `flai issue close I-0624 --reason` saying what fixed it

## Tasks
- T-4864 Decide in an ADR how the assistant edits a document under design and docs, under which permission, and which files stay closed
- T-4865 flai doc save creates a markdown document that is absent when it is given no hash
- T-4866 Add edit_documents to the assistant's permissions in the manifest and its settings
- T-4867 Grant flai doc save, flai file save, and flai adr in the assistant's role files under edit_documents, with how to edit a document
- T-4868 flai guard lets the assistant save documents under design and docs while edit_documents is on, and refuses the files the ADR keeps closed
- T-4869 Document how the assistant edits design and docs in the design and the users' guide, and close I-0624 and I-0585

## Notes

### Planning

Planned by planner-S-1131 on 2026-12-31. The plan's thread is TH-1825. It asks the operator which files the assistant may edit. The orchestrator recommended the plan's scope there, and the operator's confirmation is still open.

The cause, read in the code and not run. I-0624 gives no instance beyond its title.

- The assistant's role file gives it no file tool, and grants none of `flai doc save`, `flai file save`, and `flai adr`.
- With `run_commands` on, its shell can write most files under `design/`, but nothing checks or commits them, and it may not commit in this project.
- `closed` in `flai/internal/guard/assist.go` refuses its shell every file under `design/workflows/roles`, and inline code whose text names a closed file such as `system-flow.yaml`.

The proposed solution is a permission, `edit_documents`, off by default. It opens flai's own document commands under the design and docs folders, but for `design/workflows/`. Each checks the file and commits it on main, as the dashboard's editor does (ADR-0023). The assistant is told to write only below the marker in a convention's file, as the orchestrator asked on TH-1825 (T-4867).

Touches, where each came from. The story declared none. `flai touches suggest` was seeded with `assist.go`, `docedit.go`, `baseline/assistant.md`, `manifest_roles.go`, and `doc.go`.

| Touches | Source |
|---------|--------|
| `docedit.go`, `flai/cmd/doc.go`, and their tests | Goal: the save the assistant is to use, which makes no new document today. |
| The three copies of `assistant.md` | Goal: what the role may do. Co-change, 24%. |
| `manifest_roles.go`, `manifest_test.go`, `settings.go`, `flai/cmd/assistant.go`, and `docs/operators/settings.md` | Co-change, 16% to 27%, and layout: S-0976 added its permissions there. |
| `conditions.go`, `conditions_test.go`, `roles_test.go`, and `baseline_test.go` | Co-change, and D-0689, which names the rows a granted command needs. |
| `documents.go` and `documents_test.go` in `flai/internal/guard` | Layout: new files, beside `commit.go` and `import.go`. |
| `roles.go`, `guard.go`, `guard_tables.go`, `guard_refusals.go`, and `assist_test.go` in `flai/internal/guard`, `flai/cmd/guard.go`, and `guard_test.go` | Co-change and layout: where S-0976 and S-0981 held their commands. |
| `docs/users/flai-reference.md` | Co-change, 30%: generated from the commands' help. |
| `strategic-agents.md`, `project-manifest.md`, `flai-cli.md`, both `roles/README.md`, `docs/users/flai.md`, and `template/CHANGELOG.md` | Design: they list the assistant's permissions. |
| `design/adrs/README.md` | Design: the index row of the ADR T-4864 writes. |
| I-0624's and I-0585's files, and `design/issues/summary.md` | Criterion 2, and I-0585, which this fixes too. |

Left out, with why:

- `flai/internal/hostapi/writes_streams.go`: the dashboard's `doc.save` still asks for a hash.
- `flaiover/src`: the assistant's Settings tab draws the permissions flai lists, and S-0976 changed nothing there.
- `flai/internal/roles/roles.go`, co-change 19%: it knows flai commands already, and needed a case only for git and npm.
- `system-flow.yaml`: turning the permission on is the operator's.

Forecast 2h16m, flai's figure, unchanged. S-0976, the nearest story, spent 1h52m in progress on two permissions with an older model. This one adds one permission, but also changes `flai doc save`.

Cost of delay 100 USD a week, as `flai cod` works it out from `penalty_per_week` of 100. The orchestrator set that input, as the planner recommended on TH-1825. It is the figure S-0976 and S-0981 have, which also gave the assistant something it lacked.

No `after`: the story reads no other open story's output. S-1000, S-1002, and S-1005 change some of the same files, which a trial merge judges. S-1000 also keeps the story's role files from being saved on main, which agrees with leaving `design/workflows/` closed here.
- 2027-01-01T03:21:15Z: moved to validate: approved by orchestrator at 2027-01-01T03:20:14Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 8100eb0a6f6e1e55f9996a49b06a745ab9f58b88
- Lane: S-1131-20270101T032116Z
- Enqueued verified: 442aaaaed235705ad56473aa2e8873109bac9f2d
- At: 2027-01-01T03:29:06Z

Verdict: holds. Both criteria are met at 442aaaaed235705ad56473aa2e8873109bac9f2d, the head of story/S-1131, where the close-out passed.
- 1: flai/internal/guard/documents.go, flai/internal/guard/documents_test.go, flai/internal/guard/roles.go, flai/internal/guard/push.go, flai/internal/guard/guard.go, flai/internal/guard/guard_tables.go, flai/cmd/guard.go, flai/cmd/guard_documents_test.go, flai/internal/docedit/create.go, flai/internal/docedit/create_test.go, flai/internal/docedit/docedit.go, flai/internal/docedit/confine.go, flai/cmd/doc.go, flai/cmd/doc_test.go, flai/internal/manifest/manifest_roles.go, flai/internal/manifest/settings.go, flai/internal/roles/conditions.go, flai/internal/roles/roles.go, flai/internal/roles/documents_test.go, flai/internal/roles/baseline/assistant.md, design/workflows/roles/assistant.md, template/root/design/workflows/roles/assistant.md
- 2: design/issues/I-0624-the-assistant-doesn-t-have-the-ability-to-work-on-any-file-under-design.md, design/issues/summary.md
