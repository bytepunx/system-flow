---
id: T-4674
type: task
nature: improvement
title: flai guard holds an interpreter's code to the write rule of a strategic role and of a read-only sub-agent
status: done
parent: S-1087
owner: alex
created: 2026-12-30T06:08:51Z
updated: 2026-12-30T06:59:57Z
transitions:
  - to: ready
    at: 2026-12-30T06:48:37Z
    by: agent-S-1087
  - to: in-progress
    at: 2026-12-30T06:48:37Z
    by: agent-S-1087
  - to: done
    at: 2026-12-30T06:59:57Z
    by: agent-S-1087
stream: S-1087
tags: [flai]
touches: [flai/internal/guard/code.go, flai/internal/guard/code_languages.go, flai/internal/guard/awk.go, flai/internal/guard/effects.go, flai/internal/guard/code_test.go, flai/internal/guard/assist.go, flai/internal/guard/call.go, flai/internal/guard/roles.go, flai/internal/guard/writes.go, flai/internal/guard/writes_test.go, flai/internal/guard/writers.go, flai/internal/guard/guard_refusals.go, flai/internal/guard/guard_shell.go]
after: [T-4673]
usage:
  source: log
  seconds: 680
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 955
      output: 62105
      cache_read: 5033577
      cache_write: 219492
      cost: 4.0086
---
# T-4674 flai guard holds an interpreter's code to the write rule of a strategic role and of a read-only sub-agent

## Work

It waits for T-4673, whose code it judges.

In a new file `code.go`, find in a script's text, by its language, each form that writes a file or starts a program, as the ADR of T-4669 lists them. At the least:

| Language | Writes a file | Starts a program or runs text as code |
|----------|---------------|----------------------------------------|
| Python | `open` with a mode holding `w`, `a`, `x`, or `+`; `write_text`; `write_bytes`; `shutil`; `os.remove`, `rename`, `replace`, `mkdir` | `subprocess`, `os.system`, `os.popen`, `os.exec*`, `exec`, `eval` |
| Node | `fs`'s writing calls, such as `writeFile`, `appendFile`, `rm`, `rename`, and `createWriteStream` | `child_process`, `eval`, `new Function` |
| awk | `print` or `printf` with `>` or `>>` | a pipe to or from a command, `system` |
| Perl, Ruby, PHP, Lua, R | `open` or `File` for writing, `unlink`, `file_put_contents`, `io.open`, `writeLines` | `system`, `exec`, backticks, `qx`, `eval` |

- A path the code gives as a literal is judged as any other file the line writes. A path it does not give so, and a form that starts a program, are refused, since the guard cannot tell what they reach.
- Code the guard cannot read, as T-4673 reports it, is refused, as ADR-0361 refuses a shell's.
- Apply it where the write rule applies: `held.shellWrite` for a role, and `Decide`'s read-only sub-agent. A shell's `-c`, `eval`, `find -exec`, and `flai kluster exec` reach it too.
- The refusal says what to write instead: print the result and send it to a file with `>`, run the program in the shell and pipe it in, or give the code in a heredoc.
- For the assistant with `run_commands` on, refuse code that writes and names what `closed` holds, and pass the rest. With it off, the refusal names `run_commands`.

Start with a test that shows `python3 -c "open('design/x.md','w')"` passing for the planner today.

## Done when

- For each language, tests show a role and a read-only sub-agent refused a write outside the temporary folder, and allowed the same write to a literal path under it
- The analyzer's literal write under `design/analysis/` passes, and one under `design/system/` is refused
- A path in a variable, a joined path, a program started, a missing script file, and one over 64 KB are each refused, and each refusal says what to write instead
- Reading code passes for a role: `node -e` and `python3 -` that parse JSON from standard input or a file and print, `awk '$2 > 5'`, `awk '{print $1, ($2 > 3)}'`, and `perl -ne print`
- A story's agent, its task sub-agents, and `general-purpose` run each refused line as before
- The assistant's cases hold with `run_commands` on, off, and allowed for the message, and `run_scripts` still governs its script files
- `flai test` passes on the package

## Notes

- The reading goes by the text of the code, so code that hides what it calls gets past it. The ADR of T-4669 names that residual.
- `flai/internal/guard/call.go` is also in S-1086's T-4666, which adds a check of its own there.
