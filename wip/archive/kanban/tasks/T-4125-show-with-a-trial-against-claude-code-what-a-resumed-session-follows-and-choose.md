---
id: T-4125
type: task
nature: research
title: Show with a trial against claude-code what a resumed session follows, and choose the fix
status: done
parent: S-0975
owner: alex
created: 2026-12-16T15:25:54Z
updated: 2026-12-16T15:37:58Z
transitions:
  - to: ready
    at: 2026-12-16T15:30:27Z
    by: agent-S-0975
  - to: in-progress
    at: 2026-12-16T15:30:27Z
    by: agent-S-0975
  - to: done
    at: 2026-12-16T15:37:58Z
    by: agent-S-0975
stream: S-0975
tags: [cli]
touches: [scripts/assistant-resume-trial.sh]
usage:
  source: log
  seconds: 451
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1393
      output: 21582
      cache_read: 3679039
      cache_write: 195838
      cost: 2.7389
---
# T-4125 Show with a trial against claude-code what a resumed session follows, and choose the fix

## Work

The story's Notes infer from one transcript that claude-code keeps the first turn's prompt on `--resume`, though flai passes `--agents` and `--agent` again. Confirm it before choosing the fix. This task waits for nothing.

Write `scripts/assistant-resume-trial.sh`, POSIX `sh` under `set -eu`. It runs the installed `claude` with the flags flai gives the assistant (`flai/internal/harness/adapters.go`, `Start`): `-p`, `--agents` with a definition, `--agent assistant`, and `--session-id`, then `--resume`. The two definitions differ by one marker instruction, such as "end every answer with the word A" and then "B". The script checks which marker the resumed answer carries. It tries each candidate fix the same way:

- `--resume` with the second definition alone (today's behaviour);
- `--resume` with the current instructions and the permissions given beside the message, through `--append-system-prompt` or a marked block before the operator's message;
- a new `--session-id` with the second definition, given the conversation's earlier messages as flai keeps them.

For each it asks about the first message, to show what the conversation still knows. It prints one line per candidate: the marker seen, whether the earlier message was recalled, and the cost the result event reports. Each run is a paid call, so keep the prompts short and the model the assistant's.

Run it, and choose the fix by what it shows. Record the outcome, each candidate's line, and the choice with its reason in the narrative's `## Decisions`. The next tasks build on that choice.

## Done when

- `scripts/assistant-resume-trial.sh` passes ShellCheck and runs against the installed claude-code, printing a line per candidate.
- The narrative's `## Decisions` names what `--resume` follows, which candidate makes the next turn follow the current definition and still recall the earlier message, and the fix chosen.

## Notes
