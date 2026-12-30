---
id: T-4699
type: task
nature: remediation
title: Each harness says what it refuses in an agent's options and roles, in the words its start refuses them with
status: done
parent: S-1091
owner: alex
created: 2026-12-30T12:37:33Z
updated: 2026-12-30T13:26:55Z
transitions:
  - to: ready
    at: 2026-12-30T13:17:16Z
    by: agent-S-1091
  - to: in-progress
    at: 2026-12-30T13:17:17Z
    by: agent-S-1091
  - to: done
    at: 2026-12-30T13:26:54Z
    by: agent-S-1091
stream: S-1091
tags: [cli]
touches: [flai/internal/harness/refused.go, flai/internal/harness/refused_test.go, flai/internal/harness/adapters.go, flai/internal/harness/container.go, flai/internal/harness/harness.go]
after: [T-4698]
usage:
  source: log
  seconds: 577
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 188
      output: 12926
      cache_read: 1505856
      cache_write: 187782
      cost: 1.6316
---
# T-4699 Each harness says what it refuses in an agent's options and roles, in the words its start refuses them with

## Work

Waits for T-4698, whose rule it builds. Today an option is refused only while a start is built: by `options` in `flai/internal/harness/harness.go`, and by the loop over the roles in `subAgents` in `adapters.go`.

- Add `flai/internal/harness/refused.go`: a function that takes an agent block and how a harness name resolves to its adapter type, and returns what that adapter refuses in it, without building a start. It covers the agent's own `config`, and each role under it: a role the harness has no sub-agent for, a role on another harness type, and a role's `config`.
- `claude-code`, `opencode`, `command`, and `container` each answer for themselves. `container` answers for its inner harness and for `inner` itself. `command` refuses nothing, since the operator's own program reads the options.
- `Start` of each adapter refuses with the same function, so the two cannot differ. The start's words stay as they are.
- Each answer names the agent's key path, such as `agent role explore config effort`, before the reason. `paneRefusals` in `flaiover/src/lib/agents.ts` places a reason beside its field by those first words.
- The package takes the resolver as an argument and does not read the host configuration: `serve` and `check` both call it, and `check` cannot import `serve` (D-0714). The resolver also says which harness an agent that names none falls back to (ADR-0261).
- A role the project turns off is left out, as `subAgents` leaves it out.

## Done when

- A test reproduces I-0586's block, `roles.explore.config.effort=medium` on `claude-code`, and the function refuses it with the reason the start gives.
- A table test gives the same verdict from the function and from `Start` for each harness, over: a taken option, an unknown key, a value out of range, a role with a model alone, a role with options, a role on another harness type, a role with no sub-agent, and a role turned off.
- Tests cover an agent that is nil, a harness named `none`, and a name that does not resolve: none of them is refused for its options. An agent that names no harness is judged on the one it falls back to.
- Every message a start gave before is unchanged, as the present tests of `harness_test.go` show.

## Notes
