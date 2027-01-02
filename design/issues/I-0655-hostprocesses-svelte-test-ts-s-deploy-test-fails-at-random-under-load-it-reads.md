---
id: I-0655
title: "HostProcesses.svelte.test.ts's deploy test fails at random under load: it reads the last request after a fixed 2 ms, and the next test fails with it"
class: defect
status: open
count: 1
cost: 10m
first_reported: 2027-01-02T09:28:25Z
last_reported: 2027-01-02T09:28:25Z
updated: 2027-01-02T09:28:25Z
---

# I-0655 HostProcesses.svelte.test.ts's deploy test fails at random under load: it reads the last request after a fixed 2 ms, and the next test fails with it

## Description
HostProcesses.svelte.test.ts's deploy test fails at random under load: it reads the last request after a fixed 2 ms, and the next test fails with it

## Instances

### 2027-01-02T09:28:25Z
Story: S-1146.
S-1146's close-out (job S-1146-20270102T091722Z, at 2ca21cf0f) stopped at the flaiover tier on two tests of 4855, both in src/lib/components/HostProcesses.svelte.test.ts, which S-1146 does not touch. The host's load average was over 80, with S-1145's race tier running. The close-out's findings name one of the two, "warns before going back below a project's flai.minimum, and deploys it when confirmed", a TypeError at line 410. A scratch copy of the file, with the 2 ms wait of "deploys a chosen release once confirmed, waits for the host, and reports the version" made 40 ms, fails on two tests in the same way. That test calls settleThrough(2) at line 381 and then lastPost(), which reads the last call to the api. When the wait runs long, the panel's first poll is the last call, and it has no body. The test ends there with its poll loop still running, and that loop's calls land in the next test, whose calls[2] is then a poll. Line 215, in "upgrades, waits for the host to answer again, and reports the new version", has the same wait and the same read. Finding the POST among the calls, instead of taking the last one after a fixed time, would settle both. I-0053 and I-0557 are the same kind of fault.

## Remediation
