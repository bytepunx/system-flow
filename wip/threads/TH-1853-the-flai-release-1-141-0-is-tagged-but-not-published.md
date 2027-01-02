---
id: TH-1853
title: The flai release 1.141.0 is tagged but not published
anchor:
  path: system-flow.yaml
status: resolved
participants: [flai serve, delegate]
created: 2027-01-01T17:41:34Z
updated: 2027-01-02T10:45:22Z
---

# TH-1853 The flai release 1.141.0 is tagged but not published

On system-flow.yaml.

## Entries

### 2027-01-01T17:41:34Z flai serve
flai serve found the tag `flai/v1.141.0` in this project's history with no release of it published at 2027-01-01T16:38:58Z, 1h2m ago, and still finds none. The host runs flai 1.140.0, and stays on it until this release or a later one is published.

The run of `release-flai.yml` that publishes it ended with `failure`. [Open the run](https://github.com/bytepunx/system-flow/actions/runs/53167241062) to see why. It can be repeated there; where the cause is in the code, a later release has to carry the fix.

flai serve adds an entry here for each other release that waits an hour, and resolves this thread once a release at or above them all is published or runs on the host.

### 2027-01-01T20:32:36Z flai serve
flai serve found the tag `flai/v1.142.0` in this project's history with no release of it published at 2027-01-01T19:31:44Z, 1h1m ago, and still finds none. The host runs flai 1.140.0, and stays on it until this release or a later one is published.

The run of `release-flai.yml` that publishes it ended with `failure`. [Open the run](https://github.com/bytepunx/system-flow/actions/runs/53188125843) to see why. It can be repeated there; where the cause is in the code, a later release has to carry the fix.

### 2027-01-02T01:37:29Z flai serve
flai serve found the tag `flai/v1.142.1` in this project's history with no release of it published at 2027-01-02T00:36:43Z, 1h1m ago, and still finds none. The host runs flai 1.140.0, and stays on it until this release or a later one is published.

The run of `release-flai.yml` that publishes it ended with `failure`. [Open the run](https://github.com/bytepunx/system-flow/actions/runs/53223825631) to see why. It can be repeated there; where the cause is in the code, a later release has to carry the fix.

### 2027-01-02T02:25:06Z flai serve
flai serve found the tag `flai/v1.143.0` in this project's history with no release of it published at 2027-01-02T01:24:15Z, 1h1m ago, and still finds none. The host runs flai 1.140.0, and stays on it until this release or a later one is published.

The run of `release-flai.yml` that publishes it ended with `failure`. [Open the run](https://github.com/bytepunx/system-flow/actions/runs/53229081432) to see why. It can be repeated there; where the cause is in the code, a later release has to carry the fix.

### 2027-01-02T02:41:21Z flai serve
flai serve found the tag `flai/v1.143.1` in this project's history with no release of it published at 2027-01-02T01:40:25Z, 1h1m ago, and still finds none. The host runs flai 1.140.0, and stays on it until this release or a later one is published.

The run of `release-flai.yml` that publishes it ended with `failure`. [Open the run](https://github.com/bytepunx/system-flow/actions/runs/53230778452) to see why. It can be repeated there; where the cause is in the code, a later release has to carry the fix.

### 2027-01-02T07:34:56Z flai serve
flai serve found the tag `flai/v1.144.0` in this project's history with no release of it published at 2027-01-02T06:34:06Z, 1h1m ago, and still finds none. The host runs flai 1.140.0, and stays on it until this release or a later one is published.

The run of `release-flai.yml` that publishes it ended with `failure`. [Open the run](https://github.com/bytepunx/system-flow/actions/runs/53260751263) to see why. It can be repeated there; where the cause is in the code, a later release has to carry the fix.

### 2027-01-02T08:15:27Z flai serve
flai serve found the tag `flai/v1.144.1` in this project's history with no release of it published at 2027-01-02T07:14:32Z, 1h1m ago, and still finds none. The host runs flai 1.140.0, and stays on it until this release or a later one is published.

The run of `release-flai.yml` that publishes it ended with `failure`. [Open the run](https://github.com/bytepunx/system-flow/actions/runs/53264806830) to see why. It can be repeated there; where the cause is in the code, a later release has to carry the fix.

### 2027-01-02T09:06:09Z delegate (decision)
Verdict: Leave the unpublished flai releases as they are. The next release after the test fix carries all their changes.

Class: routine

Choice: Nothing is to be repeated. The tests that stop each release are fixed in the draft S-1235, made from I-0642, as TH-1857 decides. The first release after that story lands carries every change tagged since 1.140.0. flai serve resolves this thread itself once that release is published. Until then, a new entry here for another tagged release asks for nothing.

No act: nothing is left for the operator to carry out.

Passed over:

- Repeat each run: each tag holds the failing test

Reason: The releases fail on faults in the tests, which each tag holds, so repeating a run fails again. One later release covers them all. The host stays on 1.140.0 until then.

No source: this decision rests on none.

### 2027-01-02T09:11:09Z flai serve
flai serve found the tag `flai/v1.144.2` in this project's history with no release of it published at 2027-01-02T08:10:15Z, 1h1m ago, and still finds none. The host runs flai 1.140.0, and stays on it until this release or a later one is published.

The run of `release-flai.yml` that publishes it ended with `failure`. [Open the run](https://github.com/bytepunx/system-flow/actions/runs/53270355348) to see why. It can be repeated there; where the cause is in the code, a later release has to carry the fix.

### 2027-01-02T10:45:22Z flai serve
Resolved: flai 1.144.4 is published, at or above every release this thread names (ADR-0421).
