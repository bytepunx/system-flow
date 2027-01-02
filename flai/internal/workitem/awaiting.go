package workitem

import "regexp"

// AwaitingOperatorPrefix is the start of the reason of the blocked interval
// flai serve opens on a story in progress while a thread on it awaits the
// operator (ADR-0205, S-1067): the reason is the prefix and the thread's ID,
// and nothing else, so that a reason an agent or the operator wrote with flai
// block that only resembles it names no thread.
const AwaitingOperatorPrefix = "awaiting the operator on "

var awaitingOperatorReason = regexp.MustCompile(`^` + regexp.QuoteMeta(AwaitingOperatorPrefix) + `(TH-\d{4,})$`)

// AwaitingOperatorReason is the reason of the blocked interval that says a
// story awaits the operator on thread.
func AwaitingOperatorReason(thread string) string {
	return AwaitingOperatorPrefix + thread
}

// AwaitingThread is the thread reason names when it is exactly
// AwaitingOperatorReason of one, or "".
func AwaitingThread(reason string) string {
	if m := awaitingOperatorReason.FindStringSubmatch(reason); m != nil {
		return m[1]
	}
	return ""
}

// OpenBlock is the reason of the item's open blocked interval, the last one
// with no end, and whether there is one.
func (it *Item) OpenBlock() (reason string, open bool) {
	for i := len(it.Blocked) - 1; i >= 0; i-- {
		if it.Blocked[i].Until == "" {
			return it.Blocked[i].Reason, true
		}
	}
	return "", false
}

// AwaitingOperatorOn is the thread the item's open blocked interval names as
// awaiting the operator on, or "" when it is not blocked so.
func (it *Item) AwaitingOperatorOn() string {
	reason, open := it.OpenBlock()
	if !open {
		return ""
	}
	return AwaitingThread(reason)
}

// BlockedByHand reports whether it has an open block that an agent or the
// operator wrote: any but flai serve's own, whose reason names the thread on it
// that awaits the operator (AwaitingThread). Such a block holds the story's
// agent, and flai serve's own does not (ADR-0410 § 3).
func (it *Item) BlockedByHand() bool {
	for _, b := range it.Blocked {
		if b.Until == "" && AwaitingThread(b.Reason) == "" {
			return true
		}
	}
	return false
}
