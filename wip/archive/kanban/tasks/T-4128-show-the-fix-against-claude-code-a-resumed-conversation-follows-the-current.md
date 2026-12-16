---
id: T-4128
type: task
nature: remediation
title: "Show the fix against claude-code: a resumed conversation follows the current definition and recalls its earlier message"
status: done
parent: S-0975
owner: alex
created: 2026-12-16T15:26:24Z
updated: 2026-12-16T16:01:42Z
transitions:
  - to: ready
    at: 2026-12-16T16:01:38Z
    by: agent-S-0975
  - to: in-progress
    at: 2026-12-16T16:01:38Z
    by: agent-S-0975
  - to: done
    at: 2026-12-16T16:01:42Z
    by: agent-S-0975
stream: S-0975
tags: [cli]
touches: [scripts/assistant-resume-trial.sh]
after: [T-4127]
usage:
  source: log
  seconds: 4
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 55
      output: 845
      cache_read: 143980
      cache_write: 7664
      cost: 0.1072
---
# T-4128 Show the fix against claude-code: a resumed conversation follows the current definition and recalls its earlier message

## Work

Waits for T-4127: it shows the built fix against claude-code itself, as criterion 1 asks. The fix is T-4125's choice: the claude-code `Start` passes `--system-prompt-snapshot off` for the role `assist` on every turn (T-4126), and each turn gets flai's permissions note through `--append-system-prompt` (T-4127). Every turn resumes the conversation's session, so no definition digest is kept.

Extend `scripts/assistant-resume-trial.sh` with a mode that runs claude-code with the arguments the built flai gives, not arguments written by hand. Run two turns of one conversation in a scratch project or a scratch state folder. Prefer `flai assistant send`, which needs the `assistant` host action on and the project's HTTP MCP server running. Otherwise take both turns' arguments from the harness's `Start`.

- Between the turns, change the project's text below the role file's marker by one marker instruction. The second turn's message asks about the first, and allows no permission for itself. Check that the answer carries the new marker, recalls the first message, and does not name a permission the first message alone allowed as still allowed.
- Run it again with the role file unchanged between the turns. Check that the second turn resumes the same session id and recalls the first message.

Record each result line in the story's `## Notes` as the evidence for criteria 1, 2, 3, and 4. When the host action or the server is not available, say so in the narrative and run the harness-argument mode.

## Done when

- The trial's flai mode passes against the installed claude-code: after a change of the role file, the second turn follows the current text, recalls the first message, and is told no permission its message did not allow; with no change, it resumes the same session and recalls the first message.
- The result lines are in the story's `## Notes`.
- `scripts/assistant-resume-trial.sh` still passes ShellCheck.

## Notes
