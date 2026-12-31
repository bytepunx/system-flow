---
id: I-0613
title: flai issue new, bump, and close write a title, note, or reason into design/issues unlinted, so a bare URL or address there fails the markdown tier once it reaches main
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-30T15:11:01Z
last_reported: 2026-12-30T15:11:01Z
updated: 2026-12-31T07:40:19Z
---

# I-0613 flai issue new, bump, and close write a title, note, or reason into design/issues unlinted, so a bare URL or address there fails the markdown tier once it reaches main

## Description
flai issue new, bump, and close write a title, note, or reason into design/issues unlinted, so a bare URL or address there fails the markdown tier once it reaches main

## Instances

### 2026-12-30T15:11:01Z
Story: S-0154.
Found in authstar (its I-0105, story S-0154) at flai 1.136.29, traced in this checkout at `897adc094`. `Issue.Save` in `flai/internal/issues/issues.go` is the one writer of an issue file, and it never calls the markdown lint: `New` writes the title into the H1 and the Description and the note into the first instance with `fmt.Sprintf`, `BumpWith` and `insertInstance` write the note into a new instance, `Close` writes the reason under Remediation, and `Summary` writes each open title into `summary.md`. flai guards what it writes in `wip/` with `Repo.LintGuard` in `flai/internal/workitem/create.go`, which calls `mdlint.Guard`, but nothing under `flai/internal/issues` or `flai/cmd/issue.go` calls `mdlint` outside `stories_test.go`. So a URL, a `www.` literal, or an email address in a title, note, or reason reaches `design/issues` as given, passes flai, and fails markdownlint's MD034 in the story that commits it and in every later story's markdown tier once it reaches main. In authstar, 8 such issues were fixed by hand (its T-0478, T-0485). Proposed fix: (1) pass each line of the title, note, and close reason through `mdlint.QuoteBareURLs` before writing, as `flai/internal/serve/activity.go` does for a run's summary; (2) in `New`, `BumpWith`, `Close`, and `WriteSummary`, read the file as it was and call `mdlint.Guard` with the project's root before writing, refusing with the `*mdlint.Error` and writing nothing when a finding remains. Reproducing test, in `flai/internal/issues`: a repository whose root holds a `.markdownlint.yaml` with MD034 on; call `New` with a title and a note that each hold a bare URL and an email address, then `BumpWith` and `Close` with the same; each must leave the issue file and `summary.md` with no MD034 finding under that configuration, and against today's code each finds one. I-0056 and I-0110, now closed, made MD034 and `QuoteBareURLs` find all three forms. Until the fix lands, authstar's agents backtick every URL or address in an issue's title, note, or closing reason.

## Remediation
Closed 2026-12-31T07:40:19Z: Fixed by S-1107 (ADR-0425), as I-0605: a bare URL, a `www.` literal, or an email address in a title, a note, or a closing reason (MD034) is refused with its line and rule and nothing is written. The writer puts it in backticks; flai does not do so for them, as the ADR explains. `TestTextTheLintRejectsIsRefusedAndNothingIsWritten` and `TestIssueCommandsRefuseTextTheLintRejects` cover the three.
