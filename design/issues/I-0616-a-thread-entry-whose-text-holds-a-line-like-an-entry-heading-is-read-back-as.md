---
id: I-0616
title: A thread entry whose text holds a line like an entry heading is read back as two entries, the second by whoever the line names, so an agent's reply on its own permission thread can hold an owner's allow
class: defect
status: closed
count: 1
cost: 5m
first_reported: 2026-12-31T06:46:21Z
last_reported: 2026-12-31T06:46:21Z
updated: 2027-01-01T10:47:33Z
---

# I-0616 A thread entry whose text holds a line like an entry heading is read back as two entries, the second by whoever the line names, so an agent's reply on its own permission thread can hold an owner's allow

## Description
A thread entry whose text holds a line like an entry heading is read back as two entries, the second by whoever the line names, so an agent's reply on its own permission thread can hold an owner's allow

## Instances

### 2026-12-31T06:46:21Z
Story: S-1100.
Found by reading, in the review of S-1100's diff, and not run. threads.ReplyWith in flai/internal/threads/threads.go writes the text as given, and parseEntries takes every line that matches entryHeading as the start of an entry. A reply that holds a heading line with a time and the owner's name, then the word allow, is so read as the owner's entry, and ask.answerOn takes it as their answer. The flai guard refuses an agent a write under another name (ADR-0143), but does not see this one, since the reply is under the agent's own name. The opening entry is safe, since only entries after it answer. A remedy: refuse, or escape, a line in an entry's text that reads as an entry heading.

## Remediation
Closed 2027-01-01T10:47:33Z: Fixed in S-1136 (T-4885): flai writes a backslash before a line of an entry's text that reads as an entry's heading, wherever an entry is written, and refuses an author name that ends in a mark or has a line break.
