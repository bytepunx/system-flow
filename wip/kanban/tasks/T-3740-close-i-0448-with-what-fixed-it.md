---
id: T-3740
type: task
nature: remediation
title: Close I-0448 with what fixed it
status: backlog
parent: S-0882
owner: alex
created: 2026-12-07T23:39:11Z
updated: 2026-12-07T23:39:15Z
transitions: []
stream: S-0882
tags: [flai, flaiover]
touches: [design/issues/I-0448-the-deployments-page-s-run-checks-drops-kluster-checks-s-answer-so-a-click.md]
after: [T-3738, T-3739]
---
# T-3740 Close I-0448 with what fixed it

## Work

- Run `flai issue close I-0448 --reason "<text>"` in the story's worktree, naming what fixed it: flai serve's answer to a checks request now gives the checks log and the kind of the job that answered (T-3738), and the Deployments page shows that answer and says up front that in review a click queues nothing (T-3739).

Waits for T-3738 and T-3739: the reason names what both changed.

## Done when

- I-0448 is closed with a reason that names both fixes.

## Notes
