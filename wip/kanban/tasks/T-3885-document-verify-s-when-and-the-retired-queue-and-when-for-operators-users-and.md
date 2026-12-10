---
id: T-3885
type: task
nature: improvement
title: Document verify's when and the retired queue and when for operators, users, and the template's workflow file
status: done
parent: S-0917
owner: alex
created: 2026-12-09T05:07:58Z
updated: 2026-12-09T21:47:12Z
transitions:
  - to: ready
    at: 2026-12-09T21:20:03Z
    by: agent-S-0917
  - to: in-progress
    at: 2026-12-09T21:20:03Z
    by: agent-S-0917
  - to: done
    at: 2026-12-09T21:47:12Z
    by: agent-S-0917
stream: S-0917
tags: [flai, docs, template]
touches: [docs/operators/settings.md, docs/operators/runbooks/change-the-board.md, docs/users/flai.md, design/system/project-manifest.md, design/system/flai-cli.md, flai/internal/workflow/baseline/board.md, template/root/design/workflows/board.md, template/CHANGELOG.md, scripts/close-out.sh, template/root/scripts/close-out.sh, docs/operators/index.md]
after: [T-3867]
usage:
  source: log
  seconds: 1629
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 327
      output: 39376
      cache_read: 5355012
      cache_write: 387047
      cost: 3.9712
---
# T-3885 Document verify's when and the retired queue and when for operators, users, and the template's workflow file

## Work

It waits for T-3867, whose ADR the documents describe. It touches no file a code task touches, so it runs beside them.

- `docs/operators/settings.md`: the rows `tests[].queue` and `tests[].when` say they are retired and ignored once the workflow file decides, and name `verify`'s `when` in their place. Add a row for `verify`'s `when` if the workflow file's keys have rows.
- `docs/operators/runbooks/change-the-board.md` § "Name the suites a step runs": the `verify` syntax and example gain `when`.
- `docs/users/flai.md` ("The move needs the suites passed at the head", "Tiers left to the merge queue") and `design/system/flai-cli.md`: what `flai verify` and the close-out say of a suite `when` leaves to the batch, and the `manifest.tests-retired` advice.
- `design/system/project-manifest.md`: the `tests` example and key description point `queue` and `when` to the workflow file's `verify.when`.
- The comments on the queue and `when` in `scripts/close-out.sh` and `template/root/scripts/close-out.sh` name `verify`'s `when`. Keep the two equal.
- The workflow file's own prose, in `flai/internal/workflow/baseline/board.md` and `template/root/design/workflows/board.md`, names `when` beside `verify` in the paragraph that explains `verify`. Change the prose only, not the front matter: the template's file must not use a key before the release that reads it (ADR-0312 Consequences). Keep the two files equal, as the baseline test requires.
- `template/CHANGELOG.md`: one line under `## Unreleased` for the template's changed workflow file and close-out script.

## Done when

- Each document above describes `verify`'s `when` and the retirement as the ADR decides, with a link to it.
- `TestSettingsIndex` and the baseline workflow tests pass.
- `flai test` passes on the changed paths, the markdown lint and ShellCheck among them.

## Notes
