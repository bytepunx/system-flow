---
id: T-4849
type: task
nature: improvement
title: flai test and flai verify show what a passing tier notes about its own run
status: backlog
parent: S-1123
owner: alex
created: 2026-12-31T14:02:56Z
updated: 2026-12-31T14:08:14Z
transitions: []
stream: S-1123
tags: [cli]
touches: [flai/internal/verify/run.go, flai/internal/verify/run_test.go, flai/internal/verify/verify.go, flai/internal/verify/text.go, flai/internal/verify/text_test.go, flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/reuse.go, flai/internal/verifyrecord/record.go, flai/internal/verifyrecord/record_test.go, flai/internal/mcpserver/test.go, flai/internal/mcpserver/test_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, docs/users/flai.md, design/system/flai-cli.md, design/system/project-manifest.md]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 28
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 8
          output: 49
          cache_read: 328871
          cache_write: 60650
          cost: 0.5
---
# T-4849 flai test and flai verify show what a passing tier notes about its own run

## Work

The part of criterion 3 that a script cannot meet. It waits for nothing.

When a tier passes, flai drops what its command printed. `flai test`, `flai verify`, and the MCP tool `test` give its name, its state, and its duration. So a script that prints which tests it left out tells no agent of it.

Keep the lines a tier's command writes on stderr that begin with `note:`, whether the tier passed or failed, and show them under the tier:

- in the text and the `--json` of `flai test` and `flai verify`
- in `flai verify <story> --last`
- in the answer of the MCP tool `test`, within its 40,000 bytes

Give them a field of their own on the tier's result and on the step. The step's `note` is flai's own word on why the tier ran, and flai writes it anew when it reuses the tier. A reused tier keeps the notes of the run it is reused from.

Bound what is kept, and say how many lines were left out. Add no key to the manifest, so that an older flai still reads it.

Describe it in the section on running the tests in `docs/users/flai.md`, in the rows of `flai test` and `flai verify` in `design/system/flai-cli.md`, and beside `format` in `design/system/project-manifest.md`.

## Done when

- Tests cover a passing tier with notes, one with none, and stderr lines that are not notes. They also cover a failing tier with notes, whose findings stay as they were, and notes over the bound.
- Tests cover a tier that is stopped, a command that does not start, and a reused tier. One reuses a tier after a run that stopped before it, and one reads a record written before this change, which has no notes.
- The answer of the MCP tool `test` stays within its size with long notes.
- `flai check --strict` and the markdown lint pass.

## Notes

Written by planner-S-1123 on 2026-12-31.

- **Where it is dropped today:** `Run` in `flai/internal/verify/run.go` parses the output of the failing tier alone, and `reusedStep` in `reuse.go` empties the step's `note`.
- **A reused tier has two sources.** `reusedStep` copies the last run's step when that run reached the tier. When that run stopped earlier, such as at `flai check`, it builds the step from the suite's entry, a `Tier` of `flai/internal/verifyrecord`, which holds no notes. So keep the notes in that entry too.
- **Reuse is common.** In the last close-out of each of the 23 stories verified since ADR-0411, six reused `go-test`. If a reused tier lost its notes, the agent would not see them in the report it reads.
- **When it takes effect.** A close-out runs the tree's flai, so it shows the notes at once. The MCP tool `test` shows them once the host runs a release with this change.
