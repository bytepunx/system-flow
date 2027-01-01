---
id: S-1137
type: story
nature: feature
title: The delegate waives criteria, answers permission prompts, and agrees to the acceptance of a story that changes a protected path
status: backlog
parent: E-0046
owner: alex
created: 2027-01-01T01:44:55Z
updated: 2027-01-01T02:59:33Z
transitions: []
tags: [cli, dashboard, template]
topics: [permissions, acceptance, threads, orchestration, mcp, roles]
touches: [flai/internal/roles/baseline/delegate.md, template/root/design/workflows/roles/delegate.md, design/workflows/roles/delegate.md, flai/cmd/thread_decide.go, flai/cmd/criteria.go, flai/cmd/accept.go, flai/cmd/accept_refusal.go, flai/internal/ask/ask.go, flai/internal/threads/permission.go, flai/internal/threads/waiverask.go, flai/internal/protected/protected.go, flai/internal/roles/baseline/orchestrator.md, template/root/design/workflows/roles/orchestrator.md, design/workflows/roles/orchestrator.md, flaiover/src/lib/review.ts, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flaiover.md, flai/internal/workitem/waivers.go, flai/internal/workitem/waivers_test.go, flai/internal/workitem/front-matter-fields.txt, flai/internal/itemedit/criteria.go, flai/internal/itemedit/criteria_test.go, design/system/work-hierarchy.md, flai/internal/threads/decide.go, flai/internal/threads/decide_test.go, flai/internal/threads/permission_test.go, flai/internal/threads/waiverask_test.go, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/protected/protected_test.go, flai/internal/ask/ask_test.go, flai/internal/mcpserver/permission.go, flai/internal/mcpserver/permission_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback_test.go, flai/internal/threads/acceptask.go, flai/internal/threads/acceptask_test.go, flai/internal/threads/threads.go, flai/internal/agreement/agreement.go, flai/internal/agreement/agreement_test.go, flai/cmd/thread_decide_test.go, flai/cmd/criteria_test.go, flai/cmd/thread.go, flai/cmd/thread_test.go, flai/internal/mcpserver/thread_decide.go, flai/internal/mcpserver/thread_decide_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go, flai/internal/preview/accept_test.go, flai/cmd/accept_protected_test.go, flai/cmd/accept_queue_test.go, flai/cmd/accept_lane_test.go, flai/cmd/queue.go, flai/cmd/queue_test.go, flai/internal/mcpserver/queue.go, flai/internal/mcpserver/queue_test.go, flai/internal/hostapi/reads.go, flai/internal/hostapi/reads_test.go, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/waivers.ts, flaiover/src/lib/components/CriterionWaiver.svelte, flaiover/src/lib/components/CriterionWaiver.svelte.test.ts, design/components/flaiover/src/lib/components/CriterionWaiver.examples.json, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", design/system/flaiover-dashboard.md, flai/internal/roles/baseline_test.go, flai/internal/serve/orchestrate_test.go, design/system/workflow.md, design/system/agent-adapters.md, docs/users/flai.md, docs/users/conventions.md, docs/operators/index.md, template/CHANGELOG.md, design/conventions/work-management.md, template/root/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/conventions/delegation.md, template/root/design/conventions/delegation.md, flai/internal/threads/threads_test.go]
after: [S-1136]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 412
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 48
          output: 48068
          cache_read: 4545636
          cache_write: 289141
          cost: 4.1838
    - kind: orchestrator
      seconds: 203
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 49
          output: 348
          cache_read: 1942705
          cache_write: 432514
          cost: 3.0368
        - model: claude-sonnet-5-6
          input: 2
          output: 17
          cache_read: 12849
          cache_write: 12819
          cost: 0.0136
cost_of_delay:
  value: 283.31
  by: planner-S-1137
  at: 2027-01-01T02:12:36Z
forecast:
  duration: 3h11m
  delivery: 2027-01-03T06:24:00Z
  basis: "flai forecast's figure for 9 criteria and 88 touches; the three stories that built the parts this one extends, S-1100 on permission prompts, S-1075 on waiver threads, and S-0286 on protected paths at acceptance, took 29m, 1h56m, and 42m of agent time, 3h07m together."
  by: planner-S-1137
  at: 2027-01-01T02:12:36Z
finalized:
  by: alex
  at: 2027-01-01T02:59:33Z
---
# S-1137 The delegate waives criteria, answers permission prompts, and agrees to the acceptance of a story that changes a protected path

## Goal

Move the three answers that only the operator could give to the delegate, so that no story stops on them.

They are a waiver, the `allow` for a path Claude Code protects, and the acceptance of a story that changed such a path. The operator chose the last one on thread TH-1829: agents improving each other over time is what delegating is for. They can turn it off.

## Acceptance criteria

- [ ] On a thread that asks for a waiver, the delegate waives the criteria it names, and each waiver records `by: delegate`, the reason, and the thread
- [ ] On a permission prompt, the delegate's allow or deny reaches the waiting agent for that one path and call, and no longer needs a person's entry
- [ ] With `accept_reviews` on, the orchestrator asks on a thread about a story that changes a protected path, and accepts the story, or puts it in the merge queue, once the delegate agreed
- [ ] The agreement holds for the content of those files as the delegate read them: a rebase that leaves them alone keeps it, and a later change to one needs a new decision
- [ ] With the class `protected_paths` off, or the host action off, only the operator answers such a prompt or accepts such a story, as before; where auto-approve is on, a write still asks nobody
- [ ] The delegate cannot agree to a change of a protected file that defines the delegate itself; that stays with the operator
- [ ] flai gives the class `protected_paths` itself to the orchestrator's request to accept such a story
- [ ] A story that changes the board's workflow file is still accepted by the operator alone (ADR-0301 §7)
- [ ] The review page says who agreed and links the thread

## Tasks
- T-4893 A waiver can name the thread it was given on, in the story's front matter and wherever flai shows it
- T-4894 A decision can allow or deny a permission prompt and waive the criteria a thread asks about, and neither sends a story in review back
- T-4895 The agent that waits on a permission prompt gets the delegate's allow or deny, for that one path and call
- T-4896 A thread can ask for the acceptance of a story that changes a protected path, and a decision can agree to it for those files as they were read
- T-4897 flai thread decide and thread_decide take allow, deny, waive, and accept, and the orchestrator opens the thread that asks for an acceptance
- T-4898 The orchestrator's acceptance, and its enqueue, pass on a story that changes a protected path while the delegate's agreement stands, and the preview says who agreed
- T-4899 The review page says who agreed to the change of a protected path and links the thread, and a waiver links the thread it was given on
- T-4900 The role files tell the delegate when to allow, waive, and agree, and the orchestrator to ask it before it accepts such a story
- T-4901 The design, the guides, and the conventions say that the delegate may waive, answer a permission prompt, and agree to an acceptance, and how to keep each for the operator

## Notes

ADR-0433, sections 5 and 7, settle how this works. Write what was built into the delegate's own subsection of `design/system/strategic-agents.md`, in place of the decision that stands there.

### Planning

Planned on 2027-01-01 by planner-S-1137. The plan's thread is TH-1837.

- **After.** S-1136 writes what this one reads: `flai thread decide`, the decision entry, and the two refusals this story lifts. This one also uses the delegate's host action from S-1134 and its classes from S-1135. S-1136 waits for both, so they need no entry of their own. ADR-0433 is on main.
- **An agreement must not send the story back.** S-1136 sends a story in review back to its agent on any decision of the delegate's, as on the operator's reply. When the delegate agrees to the acceptance of a story, that decision must leave the story in review, where the orchestrator then accepts it. T-4896 builds this exception. T-4894 builds the one for an allow, a deny, and a full waiver. Settled on TH-1836.
- **Touches, all files and no folder.**
  - Declared: the first 18, kept. `accept_refusal.go` may turn out to need no change, and is dropped then.
  - Design, from ADR-0433 sections 5 and 7: the decision's forms in `decide.go`, the request in `acceptask.go`, the agreement in a package of its own, the command and the tool with their tests, and the thread on a waiver, which reaches `waivers.go`, `itemedit/criteria.go`, `front-matter-fields.txt`, and `work-hierarchy.md`.
  - Layout, found by reading every place that names a protected path or judges the orchestrator's acceptance: `preview/accept.go`, `preview/orchestrator.go`, both `queue.go`, and `hostapi/reads.go`, with their tests. `permission.go` in the MCP server and `ask.go` hold the write. `answered.go` and `threads.go` say what sends a story in review back. The tests of `flai serve` cover code S-1136 writes.
  - Layout, for the page: `Review.svelte`, `waivers.ts`, `CriterionWaiver.svelte` with its examples, and the item page, with their tests.
  - Design, for the documents that say only the operator decides these: `workflow.md`, `agent-adapters.md`, `conventions.md`, and the three conventions here and in the template.
  - Co-change, from `flai touches suggest`: `docs/users/flai.md` (53%), `design/system/flaiover-dashboard.md` (29%), `docs/operators/index.md` (21%), `docs/users/flai-reference.md` (18%), `docs/operators/settings.md` (13%), whose index of flags is generated with the reference, and `template/CHANGELOG.md` (11%).
  - Left out of it: `design/adrs/README.md`, since ADR-0433 is written; `project-manifest.md`, since no setting is added; `harness.go`, whose prompts do not change; and `template/template.yaml`, which a release changes.
- **Forecast, 3h11m.** As `flai forecast` gives it for 9 criteria and 88 touches. It stands: S-1100, S-1075, and S-0286 built the three parts this story extends, and took 3h07m together. S-1070, also on waivers, took 4h55m, so it may run over.
- **Delivery, 2027-01-03T06:24Z.** As `flai forecast` gives it, 32nd in the pull order, behind S-1136. flai plays it out again after each acceptance.
- **Cost of delay, 283.31 USD a week.** As `flai cod` works it out: this story's 3h11m of the 13h29m its epic's ten open stories are forecast at, times the epic's 1,200. The input, 8h lost each week, is the operator's, on E-0046. It was 96.43 before the touches were planned, and moves again as the other stories are.
- **What can go wrong.** A change to the files that guard agents can now reach main with no person having read it. The operator accepted that on TH-1829. What holds is that the agreement is bound to the files' content and read again at the landing. S-1140 adds the overrule that withdraws an agreement. Until then the operator turns the class off, or answers on the thread, and the agreement no longer counts.
