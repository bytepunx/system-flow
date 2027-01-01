---
id: TH-1846
title: "S-1134 is not accepted: flai guard still lets the delegate run some commands that write, and criterion 6 says it refuses them all"
anchor:
  path: wip/kanban/stories/S-1134-the-delegate-is-a-built-in-role-with-its-own-agent-settings-started-by-threads.md
  item: S-1134
status: resolved
participants: [orchestrator, alex]
created: 2027-01-01T06:46:11Z
updated: 2027-01-01T08:24:23Z
---

# TH-1846 S-1134 is not accepted: flai guard still lets the delegate run some commands that write, and criterion 6 says it refuses them all

On wip/kanban/stories/S-1134-the-delegate-is-a-built-in-role-with-its-own-agent-settings-started-by-threads.md.

## Entries

### 2027-01-01T06:46:11Z orchestrator
**Recommended:** send S-1134 back for one bounded fix, and narrow criterion 6 to what `flai guard` can read. Reply "agreed" and the story goes back to its agent with the work below.

I did not enqueue S-1134. My verifier found criterion 6 not met at `5b6b10021891`. The other seven criteria are met, the close-out passed at that commit, and flai lists no other blocker.

## The problem

Criterion 6 says the guard "refuses it every other write". The guard reads a shell line and refuses the writes it recognises. A program it does not know passes. The verifier and I read this in the code; neither of us ran it.

| What passes for the delegate | Example |
|---|---|
| A program on none of the guard's lists | `gh pr merge 12`, `docker rm x` |
| A request `curl` sends that saves no file | `curl -X POST <url>` |
| A flai command inside another program's quoted text | `trap 'flai thread resolve TH-0001' EXIT`, and the same with `watch` or `script -c` |
| A flai command in a git setting | `git -c core.fsmonitor='flai thread resolve TH-0001' status` |
| flai built from its source | `cd flai && go run . thread resolve TH-0001` |
| A script under `/tmp`, run by its bare name or through `BASH_ENV` | `PATH=/tmp:$PATH x` |
| A log entry under another role's name | `activity_log` with kind `planner` |

ADR-0414 § 8 already accepts most of this for every role: the guard is no sandbox, and it does not see unknown programs, `go run`, or a command given to a program's own flag. The story's texts do not say so. The delegate's role file says "flai guard refuses every other write". `design/system/strategic-agents.md` says the guard refuses the delegate every script file but `scripts/flai.sh`, which the `/tmp` row contradicts.

The `delegate` host action is off by default, so nothing is exposed until you turn it on.

## What the story's agent is to change

1. Refuse the delegate and its sub-agents these forms, with a test for each: a line that names flai inside an argument of `trap`, `watch`, or `script`; `git -c` with a setting that runs a command; a line that sets `PATH` or `BASH_ENV`; and `activity_log` with a kind other than `delegate`.
2. Reword criterion 6 to end "and refuses it every other write the guard can read, within the limits of ADR-0414 § 8".
3. Say the same in the three copies of `delegate.md` and in `design/system/strategic-agents.md`. Keep the instruction that the delegate writes nothing else.
4. Record one issue for what still passes: unknown programs such as `gh` and `docker`, requests `curl` sends, and `go run`.

Stop there. The branch's last commits each closed one form and a review then found another, so a longer list does not end this.

## Alternatives

- **Land it as it is.** Any reply from you here sends the story back, so do not reply. Resolve this thread, then approve S-1134 on the board. This is the quickest way to free S-1135 and the stories behind it. The gaps then stay unrecorded until someone files them.
- **Allow the delegate only a list of named programs.** This is what the verifier proposed, and only this would make criterion 6 nearly true as worded. ADR-0414 rejected such a list for roles, because each tool missing from it stops a run. Choosing it changes that decision for the delegate.

### 2027-01-01T08:24:23Z alex
Resolved.
