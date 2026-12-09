---
id: ADR-0361
title: "flai guard reads a command substitution inside double quotes, removes a backslash as the shell does, substitutes a variable the line assigns, reads a script fed or named to a shell, and passes over a flai command for help only where -h stands as a flag; under a role's rules it refuses a program or script it cannot read"
status: accepted
date: 2026-12-09
supersedes: []
superseded_by: []
refines: [ADR-0060, ADR-0143]
---

# ADR-0361 flai guard reads a command substitution inside double quotes, removes a backslash as the shell does, substitutes a variable the line assigns, reads a script fed or named to a shell, and passes over a flai command for help only where -h stands as a flag; under a role's rules it refuses a program or script it cannot read

## Context

[ADR-0060](0060-a-claude-code-pretooluse-hook-flai-guard-refuses-any-sub-agent-s-call-that.md) has `flai guard` find the commands of a shell line by splitting it, and says of every rule it keeps that a command hidden from that reading passes. [ADR-0143](0143-flai-guard-refuses-a-story-s-agent-the-planner-and-the-analyzer-a-call-that.md) lists the same residual for an author's name. The analysis of 2026-12-02 (Finding R2, [I-0442](../issues/I-0442-flai-guard-s-reading-of-a-shell-line-passes-a-refused-command-inside-a-double.md)) read five forms from the code that pass a refused command, none observed in use:

| Form | Why it passes today |
|------|---------------------|
| `echo "$(git commit -m x)"` | Inside a double quote every character joins the word, so the substitution is one word that names no program. |
| `\git commit` | A backslash stays in the word, and `\git` is no program the guard knows. |
| `e=git; $e commit` | An unquoted `$` ends a word and is dropped, so `$e` reads as the word `e`. |
| `echo 'git commit' \| sh`, `sh < f`, `sh /tmp/x.sh`, `/tmp/x.sh` | A shell's script is read for `-c`, `eval`, and a heredoc only. |
| `flai block T-1 --reason -h` | A flai command whose words hold `-h` or `--help` anywhere is passed over as a request for help, though here `-h` is `--reason`'s value. |

Each is a line an agent may write after reading a thread, a document, or a web page. The guard is what holds every sub-agent and every strategic role to its rules, so each form is a way around all of them.

## Decision

`flai guard` reads each of the five forms as the shell would run it, and, under a role's rules, refuses what it still cannot read.

1. **A substitution inside double quotes.** Inside a double quote, `$(` and a backtick open a command substitution whose text is split into commands as it is outside quotes; the double quote goes on after the substitution closes. `$((` stays arithmetic. Inside single quotes everything stays literal, as before.
2. **A backslash.** Outside single quotes a backslash is removed and the character after it kept as part of the word: it splits nothing, opens no quote, and starts no redirection, so `\git` is `git` and find's `\;` is the word `;`. A backslash before a newline joins the two lines. Inside double quotes a backslash is removed only before `$`, a backtick, `"`, `\`, or a newline, as the shell does.
3. **A variable.** An unquoted `$` stays in its word, so that a word made by an expansion reads as written, `$e` or `${e}`, and is never taken for a program it is not. A word that is wholly `$NAME` or `${NAME}` is replaced by the value the line last assigned to `NAME` before it, split at blanks, when that value is literal: an assignment that stands alone as a command, or follows `export`, `declare`, `typeset`, `local`, or `readonly`, and whose value holds no expansion. Under a role's rules, a command whose program word still holds an expansion is refused, naming the word and asking for the program written out. The program word is the first word that is not an assignment, and the first word after a wrapper that runs the next one (`env`, `sudo`, `command`, `exec`, `nohup`, `nice`, `time`, `timeout`, `stdbuf`, `xargs`), past the wrapper's flags and, for `timeout`, its duration.
4. **A script given to a shell.** The guard reads the script a shell is given wherever it can see it, as it reads a heredoc today, and checks each of its commands against the same rules:
   - fed on standard input by a pipe from `echo` or `printf`, whose arguments are the script, or from `cat` of files that exist;
   - redirected in from a file with `<`, or given as a here-string with `<<<`;
   - named as the shell's first argument that is not a flag, or to `source` or `.`;
   - run directly as a program whose path holds a `/`, when the file exists and its first line is a `#!` naming a shell, directly or through `env`.

   A file is read relative to the hook's working directory, and only while it is at most 64 KB. Under a role's rules, a shell whose script the guard cannot read is refused, naming it: a pipe from any other program, a file that does not exist when the hook runs or that cannot be read, or one over the limit. A script that git tracks under the checkout's `scripts/` folder is not read and passes, as today: it is the project's reviewed code, and the guard already reads the arguments the line gives it.
5. **`-h` and `--help`.** A flai command is passed over as a request for help only where `-h` or `--help` stands as a flag, read as `FlaiCommand` reads flags: not as the value of a flag that takes one, as in `--reason -h`, and not after `--`. The same holds in ADR-0143's own-name rule.

A role's rules are the rules that hold an agent to a role: a sub-agent's, the orchestrator's, the planner's, the analyzer's, the curator's, and those of a role a role file defines. The rules that find one kind of command for every served session, such as a write of the host configuration or the shared paths, read the forms as above and do not refuse what they cannot read, since they also judge the story's own agent, which no role's rules hold.

## Consequences

- The five forms of I-0442 are read, and `guard_test.go` and four test files of their own pin each.
- A sub-agent or a strategic role that writes a program in a variable the line does not assign, such as `"$ROOT/bin/tool"`, or pipes a script from a program other than `echo`, `printf`, or `cat`, such as `curl … | sh`, is refused, with a reason that asks for the program or the script written out. These are the lines most likely to be refused in good faith; the refusal says what to write instead.
- A story's own agent is held by no role's rules, so it is not refused what the guard cannot read; ADR-0143's own-name rule already refuses it a `FLAI_AGENT` or `FLAI_SESSION` value it cannot read.
- `FLAI_AGENT=$X` now reads as the value `$X`, not as an empty value, and is still refused under ADR-0143, since `$X` is not the agent's own name.
- Residuals the guard does not close: a script written and run by a program the guard does not know, such as `python -c`, a make target, or a package script; a command a running script builds at run time; and a file that changes between the hook and the run.
- `docs/users/flai.md` § Sub-agents, `design/system/flai-cli.md`'s `flai guard` row, and `design/system/agent-context.md`'s guard paragraph say how a line is read.

## Alternatives considered

- Refuse every line that holds a `$`, a backslash, or a pipe into a shell under a role's rules: simplest, but it refuses most of the shell lines agents write, such as `go test ./... 2>&1 | tail` or `echo "$HOME"`.
- Run the line through a real shell parser, such as `mvdan.cc/sh`: it reads quoting exactly, but adds a dependency for a reading the guard needs only at the program word, and still cannot know a variable's value from the environment or a file the line writes first.
- Read the scripts under `scripts/` too: their own expansions, such as `scripts/flai.sh`'s `"$FLAI" "$@"`, would be refused under a role's rules, refusing the project's own entry points.
- Leave the forms as residuals, as ADR-0060 did: the guard is the only thing that holds sub-agents and strategic roles to their rules, and each form is one line long.
