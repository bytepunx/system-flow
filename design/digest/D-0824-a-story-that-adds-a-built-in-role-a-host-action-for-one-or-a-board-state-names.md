---
id: D-0824
title: A story that adds a built-in role, a host action for one, or a board state names it in the lists two Go tests hold, and searches the design, docs, and command help for the other lists, which no test holds
kind: decision
sources: [S-1088, I-0513, I-0595]
topics: [conventions, template, workflow, documentation, flai]
paths: [design/conventions/strategic-agents.md, design/conventions/README.md, template/root/design/conventions/strategic-agents.md, template/root/design/conventions/README.md, CLAUDE.md, template/root/CLAUDE.md.tmpl, docs/users/index.md, flai/internal/roles/baseline_test.go, flai/internal/workflow/docs_test.go]
date: 2026-12-30
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0824 A story that adds a built-in role, a host action for one, or a board state names it in the lists two Go tests hold, and searches the design, docs, and command help for the other lists, which no test holds

I-0513: the assistant, the merger, and the state `validate` were added to flai and the board, and the lists that agents read first were left behind. S-1088 corrected them and added a test for each kind of list.

From S-1088's narrative (`wip/archive/agents/S-1088.md`, Decisions):

> The roles test also holds the first rule to `roles.BuiltinActions`, so that a host action added for a built-in role is named there too; the states test covers `docs/users/index.md` beside the two `CLAUDE.md` files.

What the tests hold:

- `TestTheStrategicAgentsConventionNamesEveryBaselineRole`, in `flai/internal/roles/baseline_test.go`: the opening and the first rule of `strategic-agents.md`, and its row in the conventions' `README.md`, name each baseline role that works no story as "the \<name>". The first rule names each such role's host action in backticks too. Both this repository's copies and the template's are read.
- `TestTheDocumentsNameEveryStateOfTheBoard`, in `flai/internal/workflow/docs_test.go`: § Work items of `CLAUDE.md` and of the template's `CLAUDE.md.tmpl`, and § Work items in one minute of `docs/users/index.md`, name in backticks every state of the board beside them.

Both fail when the heading they read is renamed. No test holds the other lists of roles, in `design/system`, `docs/`, and the help of flai's commands. S-1088's reviews found many of them stale and it corrected those near its work; I-0595, open when this was written, names those it left.

The convention's front matter `roles` still lists only the four roles whose rules it holds, so the assistant and the merger do not prime with it: "The front matter stays, so neither the assistant nor the merger primes with rules that are not theirs." A new role that follows its own role file is named in the first rule and left out of `roles` the same way.

Sources: S-1088, I-0513, I-0595.
