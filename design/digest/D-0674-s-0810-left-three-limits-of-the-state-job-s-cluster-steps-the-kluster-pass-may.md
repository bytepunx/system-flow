---
id: D-0674
title: "S-0810 left three limits of the state job's cluster steps: the kluster pass may deploy a story's pre-rebase head once, a checks step the pass never records waits out the job's two hours, and the review page labels a state job a close-out until S-0814"
kind: decision
sources: [S-0810, S-0835, S-0814, S-0923]
topics: [kluster, workflow, verify, flai, go, code, flaiover, dashboard]
paths: [flai/internal/serve/statejob.go, flai/internal/serve/kluster.go, flai/internal/kluster/deploy.go, flai/internal/hostapi/resolve_status.go, flaiover/src/lib/review.ts]
date: 2026-11-21
status: active
absorbed_by: ""
asked_again: []
cited: [S-0814, S-0835, S-0837, TH-1335, TH-1337, TH-1338]
---

# D-0674 S-0810 left three limits of the state job's cluster steps: the kluster pass may deploy a story's pre-rebase head once, a checks step the pass never records waits out the job's two hours, and the review page labels a state job a close-out until S-0814

S-0810 made the cluster's deploy and checks the last steps of a state job, which rebases the story's branch first (ADR-0312 §4). The kluster pass still runs them on its own look, and the job waits for what the pass records at the head the job left. Its narrative's Decisions (`wip/archive/agents/S-0810.md`) record what it left as it is:

> Known limits, left as they are: with a cluster configured, the baseline's entry into review now rebases the branch before the deploy (ADR-0312 §4); the kluster pass may deploy the pre-rebase head once when its look precedes the state job's start; a checks step whose run the pass never records waits out the job's limit; the dashboard's review page labels a state job as a close-out until S-0814 shows the state job.

The first is the design now (`design/system/kluster.md` § Where the cluster runs). Of the other three, two stand:

- **A pre-rebase deploy.** When the pass's look comes before the job starts, it deploys the head before the rebase, then deploys again at the rebased head.
- **A checks run never recorded.** The job's checks step waits until the job's limit, two hours, the close-out's (`design/system/flai-cli.md`, the state job).
- **The review page's label.** Closed by S-0814, below.

S-0835 (I-0362) narrowed the second. The pass now runs the checks alone for a story whose deploy passed at the head (`design/system/kluster.md` § What happens when), and the job's checks step reads that run with two changes, from S-0835's Decisions (`wip/archive/agents/S-0835.md`):

> Only its failure test for the checks, which compares r.ChecksCommit to the exact head, is widened to AtHead, so a failed checks run alone at a record before a docs-only commit fails the step instead of waiting out the job's limit (D-0674).
>
> The state job's checks step now fails only on the pass's own checks run (ChecksAskedBy flai serve) at the head as kluster.AtHead judges it. A failed run the agent asked for before review stays in the record while the pass's checks run alone, so without that the step would fail on the agent's old run as soon as the pass wrote what it tried.

A checks run the pass never records still waits out the two hours.

S-0814 closed the third. The review page now follows a state job, labelled `Runs on entering <state>`, with its steps (`design/system/flaiover-dashboard.md`, `/review/:id`), and `resolve.status` answers it with `kind` `state`. S-0814's Decisions (`wip/archive/agents/S-0814.md`) record two limits it left:

> A state job that skipped every step is not shown, as S-0810's closeout.lastJob decided, so on a project with no cluster nothing new appears on entering review.
>
> T-3485 follows a state job when the review page loads, as S-0804's stream does. A job that starts while the page is open shows after a reload. I recorded this as I-0421 rather than widen the story.

S-0923 (ADR-0358) changed two of the state job's cluster step's waits: it ends one and reports the other. A story's branch that moves off the job's head, a fast-forward included, now ends the job `stopped` with the outcome `head moved`, and the next look starts a job at the new head (ADR-0358 §3). A wait of 15 minutes or more, a checks run never recorded among them, now opens a thread for the operator on the story (ADR-0358 §4). Its narrative's Decisions (`wip/archive/agents/S-0923.md`) say why the step reads the branch, not the worktree:

> It reads the branch ref with kluster.StoryHead, as the kluster pass does, not the worktree's HEAD, which a rebase in it detaches meanwhile.

A story that changes how the kluster pass and the state job meet starts from the two limits that stand and from ADR-0358.

Sources: the Decisions of S-0810's, S-0835's, S-0814's, and S-0923's narratives.
