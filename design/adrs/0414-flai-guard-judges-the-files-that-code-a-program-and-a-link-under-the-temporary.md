---
id: ADR-0414
title: "flai guard judges the files that code, a program, and a link under the temporary folder write on a role's shell line, and refuses what it cannot read"
status: accepted
date: 2026-12-30
supersedes: []
superseded_by: []
refines: [ADR-0141, ADR-0351, ADR-0361, ADR-0382]
topics: [cli]
---

# ADR-0414 flai guard judges the files that code, a program, and a link under the temporary folder write on a role's shell line, and refuses what it cannot read

## Context

[ADR-0351](0351-flai-guard-holds-a-strategic-role-s-shell-command-to-the-folders-its-role-file.md) holds a strategic role's shell command to the folders its role file names, and [ADR-0141](0141-the-explorer-and-verifier-sub-agents-tool-grants-allow-reading-only-and-flai.md) holds a read-only sub-agent's to the temporary folder. Both read a line for its redirections and for the operands of the programs known to write. [I-0479](../issues/I-0479-flai-guard-s-reading-of-a-role-s-shell-line-knows-no-interpreter-that-writes.md) names three ways past them:

- A program that writes and that the list does not know: `python3 -c 'open("x","w")'`, `node -e`, `awk '{print > "x"}'`, `curl -o`, `tar -x`.
- `env -S 'git commit -m x'`, whose string the guard takes for the name of one program, so no rule sees the `git` in it.
- `/tmp/link`, allowed because its name begins with `/tmp`, where the link leads into the project.

Refusing every interpreter would be simple, and wrong. In the planner's past sessions 19 of 463 interpreter calls wrote a file. The rest read JSON, counted, and compared.

## Decision

**flai guard judges the files that code, a program, and a link under the temporary folder write on a role's shell line, and refuses what it cannot read.** The guard stays a reader of the line and no sandbox. Where it reads a write it judges the file. Where it can see that something is written, or run, and not what, it refuses and says what to write instead.

### 1. Whose calls

A strategic role's own shell line, the merger's and a project's own roles included, and a read-only sub-agent's. A story's agent and its writing sub-agents are not held to a folder, as before. § 2's reading of `env -S`, shells, and wrappers is of the line itself, so it serves every rule for every caller.

### 2. The command a line runs

- The string of `env -S`, in each form `env` takes, is split into words where the line is parsed.
- `fish`, `tcsh`, and `csh` are shells, as `sh` is.
- `setsid`, `ionice`, `chrt`, `taskset`, `doas`, `flock`, `busybox`, and `toybox` run the command after their flags.
- The commands of a shell script file that a line runs are judged for the files they write, as ADR-0361 has them judged for git and flai. A script git tracks under `scripts/` passes unread, as there.

### 3. An interpreter's code

The guard finds the code a line gives to `python`, `node`, `bun`, `deno`, `ts-node`, `tsx`, `perl`, `ruby`, `php`, `lua`, `Rscript`, `tclsh`, and `awk`: in a flag such as `-c` or `-e`, as `awk`'s first operand, in a here-document or here-string, or piped from `echo`, `printf`, or `cat`. It reads the script file a line names too. It then looks in that text for:

- **The language's calls that write a file.** A path given as a literal is judged as `cp`'s destination is. A path the code computes is refused.
- **The calls that start a program or run a string as code**, such as `subprocess`, `child_process`, `system`, and `eval`. They are refused: the command belongs on the line, where the guard reads it.

It reads text, not a syntax tree. A write named in a comment or a string counts, so an error is a refusal and not a write.

Code the guard cannot read is refused: code from a variable, a command substitution, or another program's output, and a file that is missing, not a regular file, or over 64 KB. A program named by a path under the temporary folder is read by its `#!` line. One elsewhere is an installed program.

**A script file the line itself writes first** is not there when the hook runs, or is a stale one. It is refused, and the refusal says to give the code on the line, as `python3 - <<'EOF'` does, or to write the file in one call and run it in the next.

### 4. Programs that write

The guard learns the operands and flags by which these write: `curl`, `wget`, `tar`, `unzip`, `zip`, `gzip`, `bzip2`, `xz`, `zstd`, `rsync`, `scp`, `split`, `csplit`, `sort -o`, `uniq`, `yq -i`, `sed`'s `w` and `e`, `ruby -i`, `gawk -i inplace`, `ed`, `ex`, `vi`, `vim`, `sponge`, `shred`, `unlink`, `mkfifo`, and `link`. One that unpacks or downloads to a name it chooses writes its folder. Reading with them passes: `curl` to standard output, `tar -t`, `gzip -dc`.

### 5. Project code and compiled programs

`make`, a package script, `python3 -m`, `go run`, and a compiled program pass. The project's `Makefile` and package scripts are its own reviewed code, and the others show the guard no text. `make -f` or `-C` with a makefile git does not track is refused, and so is `make --eval`: each is code from outside that review.

### 6. The assistant

`run_commands` governs code on the line that writes, as it governs `cp`. Off, such code is refused outside the temporary folder and the refusal names the setting. On, it passes, unless its text names one of the files and folders ADR-0382 § 2 keeps closed. A link under the temporary folder that leads to one of those is refused too. `run_scripts` alone governs a script file, which is not read for its writes: the operator who turns it on has allowed what the script does.

### 7. A path under the temporary folder

A path is under the temporary folder when it leads there once every link in it is followed, each `..` from where the links before it lead. A link that leads nowhere yet is followed to its target, since a write creates it. One that cannot be followed is outside.

`/dev/null`, `/dev/stdout`, `/dev/stderr`, `/dev/stdin`, `/dev/tty`, `/dev/zero`, `/dev/full`, and `/dev/fd/N` pass by name. No other device does.

A line that makes a link under the temporary folder, with `ln` or `cp`'s `-s` and `-l`, is judged for what it links to, since a later command on the line could write through it.

### 8. What the guard still does not see

- Code that hides what it calls, such as `getattr(os, "rem" + "ove")`, and what a library or an imported module writes for it.
- What § 5 lets pass, and any program or interpreter that is on no list.
- A variable or a command substitution inside a name past a literal temporary folder, as in `/tmp/$x`.
- A link another process makes between the hook and the run, one the line makes by unpacking or moving it, and a hard link made earlier.
- A command given to a program's own flag, such as `git -c core.pager`.
- For the assistant with `run_commands` on, a file that holds a secret or a login: the closed list names no `.env`, no `~/.ssh`, and no credential file.

## Consequences

- A role that reads with `python3 -c`, `awk`, or `jq` works as before. One that wrote a script to the temporary folder and ran it on one line gives the code in a here-document instead.
- Some code that only reads is refused, such as a script that names `subprocess` in a comment, or one that opens a computed path for writing under the temporary folder. The refusal names the call, so the agent can write the path out.
- Each language's calls are a table to keep. A new one in a language's library passes until the table holds it.
- The merger is held to its conflicting paths by the same reading, so code or a download that writes another file is refused it.
- A link in the temporary folder that leads to a folder outside it, such as a cache on another disk, no longer passes as temporary.

## Alternatives considered

- **Allow only programs known to read.** ADR-0382 rejected it for the assistant: the list would have to hold every tool a role runs, and each one missing stops a run.
- **Refuse all code on a line.** By the planner's count it would refuse 444 calls that read for 19 that write.
- **Run a role's shell in a sandbox, such as bubblewrap or Landlock.** It would hold every program, and it is the only one of these that would. It needs a program or a kernel feature that not every host has, does not run on macOS, and would have to let flai and git write the project they are run in. It remains open for a later decision, and this one does not stand in its way.
- **Parse each language.** A parser for a dozen languages is a large dependency for a hook that runs before every command, and code that hides a call hides it from a parser too.
- **Leave code alone and tell the roles not to write.** Their instructions say so today.
