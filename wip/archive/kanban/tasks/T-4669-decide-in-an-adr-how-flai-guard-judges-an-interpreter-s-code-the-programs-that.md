---
id: T-4669
type: task
nature: improvement
title: Decide in an ADR how flai guard judges an interpreter's code, the programs that write, env -S, and a path under the temporary folder
status: done
parent: S-1087
owner: alex
created: 2026-12-30T06:07:38Z
updated: 2026-12-30T06:20:31Z
transitions:
  - to: ready
    at: 2026-12-30T06:14:17Z
    by: agent-S-1087
  - to: in-progress
    at: 2026-12-30T06:14:18Z
    by: agent-S-1087
  - to: done
    at: 2026-12-30T06:20:31Z
    by: agent-S-1087
stream: S-1087
tags: [flai]
touches: [design/adrs/README.md]
usage:
  source: log
  seconds: 373
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 210
      output: 13657
      cache_read: 1106862
      cache_write: 48265
      cost: 0.8815
    - model: claude-sonnet-5-6
      input: 54
      output: 56060
      cache_read: 2608347
      cache_write: 532190
      cost: 2.152
---
# T-4669 Decide in an ADR how flai guard judges an interpreter's code, the programs that write, env -S, and a path under the temporary folder

## Work

I-0479 recommends no solution. The story's Notes propose one: check it against the code, change what does not hold, and record the decision with `flai adr new`. It refines ADR-0141, ADR-0351, ADR-0361, and ADR-0382. The ADR's own file is the story's `design/adrs/` touch.

Settle these, each with its reason:

- **Whose calls.** A strategic role's own, and a read-only sub-agent's: the two that ADR-0351 and ADR-0141 hold to a write rule. A story's agent and its task sub-agents write as before.
- **An interpreter's code.** What the guard reads of it, which forms write a file or start a program, which paths it can judge, and what it refuses because it cannot tell.
- **A script file the line itself writes before it runs it.** It is not there when the hook runs. ADR-0361 refuses a shell such a file. All 17 script files counted in past planner sessions were of this kind, so say what the refusal tells the agent to write instead.
- **`make`, a package script, `python3 -m`, and a compiled program.** Say which pass, as the project's own reviewed code or as a named residual, and which are refused, such as `make -f` with a file git does not track.
- **The assistant.** What `run_commands` on and off means for code that writes, and that `run_scripts` still governs a script file.
- **A link under the temporary folder.** Which paths are resolved, and which device files under `/dev` pass by name.

Weigh these alternatives and record why not:

- An allow-list of programs known to read. ADR-0382 rejected one for the assistant.
- Refusing all code given on a line. By the planner's count of past planner sessions, 19 of 463 interpreter calls write a file, so it would refuse mostly reads.
- A sandbox around a role's shell, such as bubblewrap or Landlock.

## Done when

- An accepted ADR answers each point above, and `design/adrs/README.md`'s index lists it
- It lists what the guard still does not see, so that criterion 1 is judged against a stated bound
- `flai check --strict` passes

## Notes
