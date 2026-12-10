---
id: D-0739
title: Since markdownlint-cli2 0.24.2, an email address right after a word and a colon is a bare email (MD034), so flai's mdlint no longer lets a colon directive take it first
kind: decision
sources: [S-0926, I-0462]
topics: [flai, cli, go, code, tooling]
paths: [flai/internal/mdlint/inline.go, flai/internal/mdlint/mdlint_test.go, flai/internal/mdlint/testdata/cases/expected.txt, scripts/tools/markdownlint/package.json]
date: 2026-12-10
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0739 Since markdownlint-cli2 0.24.2, an email address right after a word and a colon is a bare email (MD034), so flai's mdlint no longer lets a colon directive take it first

S-0926 (I-0462) moved the markdownlint-cli2 pin from 0.20.0 to 0.24.2 for two high npm advisories. Regenerating flai's mdlint fixtures then gave four new MD034 findings in `testdata/cases/email.md`, each an address right after a word and a colon. Its narrative's Decisions (`wip/archive/agents/S-0926.md`):

> markdownlint 0.42.2 loads micromark's directive extension without text directives (directiveNoInline in lib/micromark-parse.mjs), so no :name takes the address first, as it did under 0.20.0. mdlint's directive check in bareEmail is removed, and TestBareEmailAfterAColonOfS0926 holds the case.

So `bareEmail` in `flai/internal/mdlint/inline.go` reports such an address as markdownlint now does. Keep it that way while the pin stays at 0.24.2 or later, and regenerate the fixtures with `scripts/mdlint-fixtures.sh` when the pin moves again, since a markdownlint upgrade can move an MD034 edge.

Sources: S-0926, I-0462.
