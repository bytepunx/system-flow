---
id: T-4673
type: task
nature: improvement
title: flai guard finds the code an interpreter is given, on the line, in a heredoc or a pipe, or in a script file
status: backlog
parent: S-1087
owner: alex
created: 2026-12-30T06:08:37Z
updated: 2026-12-30T06:08:37Z
transitions: []
stream: S-1087
tags: [flai]
touches: [flai/internal/guard/interpreters.go, flai/internal/guard/interpreters_test.go, flai/internal/guard/guard_shell.go, flai/internal/guard/guard_shell_test.go, flai/internal/guard/guard_scripts_test.go]
after: [T-4672]
---
# T-4673 flai guard finds the code an interpreter is given, on the line, in a heredoc or a pipe, or in a script file

## Work

It waits for T-4672, which changes the same Go package.

`interpreted` says where an interpreter's script file is and drops the code a line gives. Have it give the code too, with the language it is in, for every interpreter in `interpreters`:

- the value of a code flag, glued or apart, each one when there are several, as in `perl -e a -e b`
- `awk`'s first operand, and the file `-f` names
- a heredoc's body, a here-string's text, and what `echo` or `printf` pipes in. `parse` keeps no heredoc body on the command it feeds: keep it, without splitting it into commands
- the text of a script file named, fed with `<`, or piped by `cat`, read with `readScript` under the limits ADR-0361 set, and why it cannot be read when it cannot
- `deno eval`, `lua -e`, `Rscript -e`, and `php -r`, whose code the tables may not mark as such today

A script git tracks under `scripts/` is not read and passes, as a shell's does. `python3 -m` gives no code.

This task finds the code and judges none of it: no verdict changes.

## Done when

- A table test gives, for each form and interpreter above, the code and its language, with quoted and unquoted heredocs, `<<-`, and two heredocs on one line
- A heredoc for an interpreter whose text names `git commit` or a flai write still passes, as I-0058 asks
- A script file that is missing, is over 64 KB, is a pipe or a folder, or is another program's output comes back with that reason, not as empty code
- An interpreter with no script and no input the line shows gives no code and no error
- Every existing test of the package passes unchanged

## Notes
