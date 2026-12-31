---
id: ADR-0425
title: "flai issue new, bump, and close refuse an issue whose markdown the project's lint rejects, as flai's wip and digest writes do"
status: accepted
date: 2026-12-31
supersedes: []
superseded_by: []
refines: [ADR-0061, ADR-0318]
---

# ADR-0425 flai issue new, bump, and close refuse an issue whose markdown the project's lint rejects, as flai's wip and digest writes do

## Context

[ADR-0061](0061-flai-lints-the-markdown-it-writes-in-wip-with-its-own-implementation-of-the.md) has flai lint the markdown it writes in `wip/`, and [ADR-0318](0318-flai-digest-new-and-edit-refuse-an-entry-whose-markdown-the-project-s-lint.md) has it lint digest entries, because both are written in the main checkout, where no story's lint runs. Issues are written the same way, by `flai issue` and by the MCP tools `issue_new`, `issue_bump`, and `issue_close`, and nothing linted them.

[I-0605](../issues/I-0605-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md) is what followed. I-0603's note held a file pattern with an asterisk twice in a line, which is MD037. It was committed straight to main and stopped S-1095 in the validating lane, with nothing of S-1095's wrong. [I-0613](../issues/I-0613-flai-issue-new-bump-and-close-write-a-title-note-or-reason-into-design-issues.md) reports the same for a bare URL, a `www.` literal, and an email address (MD034) in a title, a note, or a closing reason.

## Decision

`issues.New`, `Bump`, `BumpWith`, and `Close` lint the issue as they would write it with the project's markdownlint configuration, through `workitem.Repo.LintGuard`, before they write it. Each finding the write brings refuses it, with the rule and the line; nothing is written, and the issue in memory stays as it was. A finding the issue already had refuses nothing. Each takes the project, so that none can be called without the lint. A project with no markdownlint configuration is not linted, and a configuration that cannot be read refuses the write, naming the error.

`New` also lints `summary.md` as it would be with the new issue in it, and refuses a title that brings a finding there. The summary holds every open issue's title, and a rule can hold for a whole document, such as MD049, which wants one style of emphasis. Only a new issue adds a title, so a bump or a close needs no such check.

The text is refused, not put in backticks for its writer. A title is written as `workitem.CleanTitle` gives it, as a work item's is, so a full stop, comma, semicolon, colon, or exclamation mark at its end is dropped (MD026), and an open issue is looked for under the cleaned title. `summary.md` escapes a pipe in a title, which would end the table's cell (MD056).

`LinkStory`, `ChargeStrategic`, `Fold`, and the merge of an issue file at a rebase are not linted. They write no text from outside, and a refusal there would stop a sync or an acceptance over text already in the repository.

## Consequences

- Text the lint rejects no longer reaches main through flai's issue commands, so it stops no other story in the validating lane. The writer is told the rule and the line, and writes it again with the pattern, the URL, or the address in backticks.
- `flai check --record-issues` composes a note from other files' findings, so it puts each finding's message in a code span. Otherwise the refusal could stop a close-out.
- A hand edit of an issue's body is still caught only by the project's own markdown lint.
- `summary.md` is linted with the issues of one checkout. Titles that two branches add apart, with different styles of emphasis, can still bring a finding to the summary written when both have landed.

## Alternatives considered

- **Put a URL or an address in backticks for the writer**, as I-0613 proposes with `mdlint.QuoteBareURLs`. Lost: it changes the writer's words, and it does not cover I-0603's pattern, so the refusal is needed anyway.
- **Lint `design/issues` in `flai check`.** Lost, as in ADR-0318: it reports the text after it is written, and possibly on main.
