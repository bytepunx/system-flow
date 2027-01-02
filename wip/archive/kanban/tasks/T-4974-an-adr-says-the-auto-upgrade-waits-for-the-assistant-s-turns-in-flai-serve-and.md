---
id: T-4974
type: task
nature: remediation
title: An ADR says the auto-upgrade waits for the assistant's turns in flai serve, and that a turn flai serve's stop cuts says so
status: done
parent: S-1148
owner: alex
created: 2027-01-02T10:26:16Z
updated: 2027-01-02T11:44:39Z
transitions:
  - to: ready
    at: 2027-01-02T11:42:42Z
    by: agent-S-1148
  - to: in-progress
    at: 2027-01-02T11:42:42Z
    by: agent-S-1148
  - to: done
    at: 2027-01-02T11:44:39Z
    by: agent-S-1148
stream: S-1148
tags: [cli, adr]
touches: [design/adrs/README.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/adrs/0441-the-auto-upgrade-waits-for-the-assistant-s-turns-from-the-dashboard-as-it-waits.md]
usage:
  source: log
  seconds: 117
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 156
      output: 6234
      cache_read: 932531
      cache_write: 54360
      cost: 0.7467
    - model: claude-sonnet-5-6
      input: 34
      output: 17642
      cache_read: 1031239
      cache_write: 190062
      cost: 0.7548
---
# T-4974 An ADR says the auto-upgrade waits for the assistant's turns in flai serve, and that a turn flai serve's stop cuts says so

## Work

Write the ADR with `flai adr new` and accept it. It refines ADR-0320, whose drain counts the jobs of the verify pass and, since ADR-0335, of the kluster pass, and ADR-0374 §2, which runs the dashboard's turns in flai serve's process under the project's context. I-0536 is the case: the drain does not count a turn, and `waitTurn` in `flai/internal/serve/assistant.go` takes every end of its context for the operator's stop.

The plan proposes these decisions. Change one with a reason if the code speaks against it.

1. **The upgrade waits for turns.** While a turn the dashboard sent runs in any served project, flai serve asks the host for no upgrade, as for a job, within the same 45 minutes from the look that first found it waiting. A turn of `flai assistant send` runs in the shell's own process, which the restart does not stop, and is not counted.
2. **The operator can still talk to the assistant meanwhile.** A message sent while the upgrade waits starts its turn, and the upgrade waits for that one too. Holding messages as requests for jobs are held would shut the operator out for up to 45 minutes whenever a close-out runs. The 45 minutes keep a long conversation from holding the upgrade for good.
3. **No turn starts once the host is being asked.** From the moment flai serve asks the host until the host refuses or the restart comes, a send is refused with nothing written. The refusal names the release and says to send the message again once flai serve is back.
4. **A cut turn names its cause.** A turn that flai serve's stop cuts ends `failed`, not `stopped`, with no `stopped` time. Its why says that flai serve cut it, and when. It names the release when flai serve had asked the host for one, says so when flai serve only stopped serving the project, and says to send the message again. `stopped by the operator` is left for the operator's own stop, such as Ctrl-C in `flai assistant send`.
5. **A cut turn feeds no budget state**, as a stopped one feeds none, since its end says nothing of the provider.

Fix the words of the why and of the refusal in the ADR: the code and the guides both use them. Say what stays as it is: an upgrade the operator asks for, with `flai host upgrade` or from the dashboard, does not wait, and a turn it cuts is not run again. Say why a cut turn is not resumed on its own: it may have acted already, and the operator can say what they want next.

Bring these in line:

- `design/system/strategic-agents.md`: the outcome table of "How a turn runs", and "From the dashboard".
- `design/system/flai-cli.md`: "It catches up, or asks" and "Across a restart (S-0846)".

It waits for nothing. The other tasks build on its decisions.

## Done when

- The ADR is accepted, links ADR-0320, ADR-0335, ADR-0373, and ADR-0374, and states each decision above or why it differs.
- The two design documents describe what the upgrade waits for, and the outcome and words of a turn that is cut.
- `flai check --strict` and the markdown lint pass.

## Notes
