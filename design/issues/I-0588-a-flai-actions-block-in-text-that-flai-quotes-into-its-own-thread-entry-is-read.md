---
id: I-0588
title: A flai-actions block in text that flai quotes into its own thread entry is read back as the entry's actions, so a move's reason written by someone else can put a button in front of the operator
class: impression
status: open
count: 1
first_reported: 2026-12-30T05:54:15Z
last_reported: 2026-12-30T05:54:15Z
updated: 2027-01-02T09:00:36Z
---

# I-0588 A flai-actions block in text that flai quotes into its own thread entry is read back as the entry's actions, so a move's reason written by someone else can put a button in front of the operator

## Description
A flai-actions block in text that flai quotes into its own thread entry is read back as the entry's actions, so a move's reason written by someone else can put a button in front of the operator

## Instances

### 2026-12-30T05:54:15Z
Story: S-1068.
Report: design/analysis/2026-12-30-all.md.
Found by the analysis of 2026-12-30 (Finding 6), run as S-1068's analyzer step. ADR-0402 §2 has only flai write actions on a thread entry. The write side holds that; the read side trusts the fenced block wherever it stands in a flai-authored entry, and flai's entries quote text flai did not write: the reason of a send-back by hand, and possibly other reasons and outputs. A multi-line reason that holds a flai-actions block would be drawn as buttons under flai's name, with a label and parameters of the writer's choosing. The operator still has to click, and the method's host action must be on; with settings on, a forged settings.action button could turn a host action on. No instance. One send-back by hand with such a reason, on a test project, confirms or refutes it. Ways out: keep an entry's actions out of the body (front matter flai writes), escape or refuse the fence in quoted text, or check each parsed action against the registry of specs for the entry's kind.

## Impact
Read at 0da81042c, not run. flai/internal/threads/threads.go: withActions (lines 210 to 216) refuses actions to an author that is not flai's own on write, but parseEntries (lines 384 to 397) runs takeActions on the text of every entry whose author is flai or flai serve, and takeActions (lines 184 to 206) checks only that the block's JSON is an array of actions, not which method each names nor who wrote the block. flai/internal/sendback/sendback.go ByHandText (lines 800 to 809) writes a hand send-back's reason whole into a thread flai authors. As the explorer read it: cmd/mcphttp.go lines 262 to 263 take an unbound caller's name from X-Flai-Agent and SafeAgent keeps "flai"; flaiover/src/routes/api/actions/+server.ts line 98 checks only that the connected flai offers the method; the host action gates in flai/internal/hostapi/writes_methods.go line 269 hold at the click.

## Remediation

Found by the analysis in [2026-12-30-all.md](../analysis/2026-12-30-all.md).

Story S-1218 remediates this issue, created from it at 2027-01-02T09:00:36Z.
