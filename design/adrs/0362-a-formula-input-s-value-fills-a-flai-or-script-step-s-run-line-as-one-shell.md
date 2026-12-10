---
id: ADR-0362
title: "A formula input's value fills a flai or script step's run line as one shell word, a control character in it is refused, and flai check reports a use written inside quotes"
status: accepted
date: 2026-12-10
supersedes: []
superseded_by: []
refines: [ADR-0238]
topics: [cli, orchestration, template, conventions]
---

# ADR-0362 A formula input's value fills a flai or script step's run line as one shell word, a control character in it is refused, and flai check reports a use written inside quotes

## Context

[ADR-0238](0238-a-formula-is-a-markdown-file-under-design-workflows-formulas-whose-front-matter.md) §4 lets a formula use an input as `{{name}}` in a step's run, and its Consequences say that a value is filled in as text: a value with shell characters reaches a flai or script command line as written, and the formula's author quotes it where it matters. The filled line is what the step's task tells the instance's agent to run in its shell, from the story's worktree or the main checkout.

[I-0393](../issues/I-0393-a-formula-input-s-value-is-substituted-raw-into-a-step-s-command-line-and-only.md) found the cost. A value holding `;`, `$(...)`, a backtick, or a newline ends the command or adds one, and the agent runs it with the operator's rights. The author cannot quote safely: a value that holds the quote the author chose closes it. The issue named the baseline `publish` formula's `judgement` input, which [ADR-0273](0273-under-judgement-the-orchestrator-s-judgement-reaches-the-publish-formula-as-an.md) filled from the orchestrator's own words. [ADR-0316](0316-a-publish-the-orchestrator-starts-is-a-release-publish-call-and-makes-no-story.md) superseded ADR-0273 and retired that formula, but the cause, `formulas.Fill` on a run line, still stands for any formula a project writes.

## Decision

**flai fills a formula input's value into a `flai` or `script` step's run line as one shell word, which it quotes itself. `flai formula run` refuses a value with a control character for an input a run line uses. `flai check` reports a run line that writes a use inside quotes or after a backslash.** This refines ADR-0238 §4, §6, §7, and its Consequences bullet on filling; the rest of it stands.

1. **A run line takes each value as one shell word.** `Formula.Filled` fills each `{{name}}` in a flai or script run line with `formulas.ShellWord` of its value. The word is the value bare when the value is not empty and holds only letters, digits, and `_ . / : @ % + , -`. Otherwise it is the value in single quotes, with each `'` in it written as `'\''`. sh, bash, and zsh read either form back as the value. `=` is not in the bare set, because zsh expands a word that starts with it.
2. **The rest takes each value as text.** The formula's title, its description, each step's title, and a role step's prompt are filled as before, with `formulas.Fill`. No shell runs them.
3. **A control character in a run line's value is refused.** `Formula.Resolve`, so `flai formula run` before it writes anything, refuses a value that holds a control character, as `unicode.IsControl` has them: newline, tab, carriage return, NUL, DEL, and C1. It refuses only for an input a flai or script run line uses, and names the input and the first step whose run line uses it. A run line is one command line in a task, and such a character would end or break it, so what the agent copies would not be what flai filled. For a value given with `--input` it asks for the value on one line; for a default it points at the formula file. A value only a title, description, or prompt uses may hold one.
4. **A quoted use is a finding.** `flai check` reports `formulas.file` on a flai or script run line that writes `{{name}}` inside single or double quotes, or after a backslash. There the filled word is not one word, or not the value: `"{{name}}"` filled with `a b` reads as `'a b'`, quotes included. The finding asks the author to write the use bare.
5. **`role_run`'s line is quoted the same way.** When the MCP tool `role_run` cannot start a role, it names the `flai role run ... --input name=value` line to run on the host, with each value written as `formulas.ShellWord` writes it.

## Consequences

- A value reaches the command a step runs as one argument, whatever it holds: what the agent copies from the task's `## Work` is what runs, and a value can no longer end the command or add one.
- A formula that quoted a use, as ADR-0238's Consequences told its author to, now has a `formulas.file` finding, and `flai formula run` refuses it until the author writes the use bare. No formula in this repository or the template quotes one.
- A value with a newline or a tab cannot reach a run line. A formula that needs one takes the value in a role step's prompt, or reads it from a file the run line names.
- A bare-safe value, such as a version, a path, or an ID, fills a run line exactly as before, so the tasks of existing formulas read the same.
- `flai formula show` prints the steps' run lines unfilled, with `{{name}}` as the author wrote it, so it is unchanged.
- The strategic-agents design, `flai-cli.md`'s `flai formula run` row, the formulas README in this repository and the template, the user guide's § A story from a formula, and the operators guide's § Writing and running a formula say how a value fills a run line.

## Alternatives considered

- **Pass each value to the step in an environment variable**, with the run line naming `"$name"`. It keeps the value out of the line, but a flai step names no shell variables, and the agent runs the task's line in its own shell, where flai sets no environment; the line it copies would no longer say what runs.
- **Refuse every value that is not bare-safe.** Simple and strict, but it refuses ordinary values such as a sentence, a path with a space, or a version range, which a role step's prompt and a quoted word take safely.
- **Leave quoting to the author**, as ADR-0238 did. The author cannot quote a value that holds the quote they chose, and nothing checks it; I-0393 is the result.
