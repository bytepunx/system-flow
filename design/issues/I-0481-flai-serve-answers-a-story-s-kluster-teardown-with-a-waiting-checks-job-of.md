---
id: I-0481
title: flai serve answers a story's kluster teardown with a waiting checks job of another kind, which a look queued redundantly and later drops unrun, so the agent sent back from review cannot tear its namespace down
class: blocker
status: closed
count: 1
cost: 15m
first_reported: 2026-12-16T08:43:52Z
last_reported: 2026-12-16T08:43:52Z
updated: 2026-12-17T12:04:35Z
---

# I-0481 flai serve answers a story's kluster teardown with a waiting checks job of another kind, which a look queued redundantly and later drops unrun, so the agent sent back from review cannot tear its namespace down

## Description
flai serve answers a story's kluster teardown with a waiting checks job of another kind, which a look queued redundantly and later drops unrun, so the agent sent back from review cannot tear its namespace down

## Instances

### 2026-12-16T08:43:52Z
Story: S-0107.
Transferred from the authstar project, where it was I-0086, worked by authstar's story S-0107 (not this project's S-0107), as authstar's D-0107 asks for a defect in flai. On 2026-12-07 (serve.log, UTC): authstar's S-0093 deploy asked by its agent passed at 23:28:30Z and ran its checks tail; at 23:29:27Z a look queued a second 'checks S-0093' (S-0093-checks-20261207T232927Z) for its review state while that tail ran. The tail failed at 23:32:57Z. The look's checks job then waited behind S-0092's and S-0097's deploys. The operator sent S-0093 back at 23:39:43Z; three kluster_teardown requests at 23:40:18Z, 23:40:37Z, and 23:40:46Z were each answered 'kluster request answered with the job of its story', job_kind checks, ahead 1, and queued nothing, while flai kluster deployments listed nothing for s-0093. At 23:44:24.988Z the checks job was taken and refused with no log line, S-0093 being in progress and the job not asked for; S-0092's teardown started 8 ms later. The agent stopped asking and the operator tore s-0093 down by hand. Still so at flai 1.122.8 (e45220b10), all in flai/internal/serve: kluster_requests.go answerRequest, the 'one job per story' rule (line 217), answers a teardown with any waiting job of the story whatever its kind; kluster.go enqueue skips a look's job only when a running job has the same kind, story, and head, so it queues a checks job while the story's deploy with the same checks as its tail runs; kluster.go runIn refuses a look's checks job for a story that left the state silently, so the agent answered with it never sees it end. Fix to build: answer a teardown with a job of the story only when that job is a teardown or runs, and let the teardown take the place of a waiting look job of the story that no agent asked for; do not queue a look's checks job while the story's deploy with a checks tail runs. Cost: 15m for S-0093's teardowns and the question on authstar's TH-0185.

## Remediation

Story S-0993 remediates this issue, created from it at 2026-12-17T08:26:36Z.
Closed 2026-12-17T12:04:35Z: S-0993 (ADR-0389): klusterPass.answerRequest answers a request with a waiting job only when an agent asked for it and it fits (answeredWith), so a teardown is answered only by a running job or an asked teardown, and the asked job takes a look's waiting job's place (queueAsked); klusterPass.enqueue queues no checks run while its story's deploy at that head runs or waits; and a look's job refused unrun is logged as kluster job not run (notRun)
