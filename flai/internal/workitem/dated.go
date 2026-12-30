package workitem

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// datedReason is the one form of the reason of a blocked interval that ends
// at a date (ADR-0418 §3): the time in UTC to the second, then why.
var datedReason = regexp.MustCompile(`^until (\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z): \S.*$`)

// DatedReason is the reason of the blocked interval that waits for until,
// saying why on one line.
func DatedReason(until time.Time, why string) string {
	return "until " + until.UTC().Format(TimeFormat) + ": " + strings.Join(strings.Fields(why), " ")
}

// DatedUntil is the time reason waits for when it is exactly a DatedReason,
// and whether it is one: a reason that only resembles it names no time.
func DatedUntil(reason string) (time.Time, bool) {
	m := datedReason.FindStringSubmatch(reason)
	if m == nil {
		return time.Time{}, false
	}
	at, err := time.Parse(TimeFormat, m[1])
	return at, err == nil
}

// BlockedUntil is the time the item's open blocked interval waits for, and
// whether it is blocked until one.
func (it *Item) BlockedUntil() (time.Time, bool) {
	reason, open := it.OpenBlock()
	if !open {
		return time.Time{}, false
	}
	return DatedUntil(reason)
}

// ParseUntil reads the date of a dated block: a UTC date, as its midnight,
// or an RFC 3339 time, to the second.
func ParseUntil(s string) (time.Time, error) {
	if at, err := time.Parse(time.DateOnly, s); err == nil {
		return at, nil
	}
	at, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%q is neither a date, such as 2027-01-04, nor an RFC 3339 time, such as 2027-01-04T09:00:00Z", s)
	}
	return at.UTC().Truncate(time.Second), nil
}

// BlockUntil blocks story it until a date, with why, for the mover m, whom
// by names (ADR-0418). A story in a state of the active kind gives up its
// lane: it moves back to the state the pull takes from in the same write,
// under that move's by and rules, which checks answer as they answer
// TransitionChecked's, and its epic follows. In any other open state it
// stays where it is, and the result is empty. flai serve's own awaiting
// block is closed and the dated one opened; any other open block refuses it.
// A refusal writes nothing, and leaves it to be read again.
func (r *Repo) BlockUntil(it *Item, until time.Time, why, by string, m workflow.Mover, now time.Time, checks MoveChecks) (*MoveResult, error) {
	switch {
	case it.Type != Story:
		return nil, fmt.Errorf("%s is a %s: only a story is blocked until a date", it.ID, it.Type)
	case strings.TrimSpace(why) == "":
		return nil, errors.New("a reason is required")
	case !until.After(now):
		return nil, fmt.Errorf("%s has come already: there is nothing for %s to wait for", until.UTC().Format(TimeFormat), it.ID)
	}
	if it.AwaitingOperatorOn() != "" {
		if err := UnblockItem(it, now); err != nil {
			return nil, err
		}
	}
	if reason, open := it.OpenBlock(); open {
		return nil, fmt.Errorf("%s is already blocked: %s; unblock it first", it.ID, reason)
	}
	if err := BlockItem(it, DatedReason(until, why), now); err != nil {
		return nil, err
	}
	wf := r.Flow()
	if !IsKind(wf, it.Status, workflow.KindActive) {
		return &MoveResult{}, r.Save(it)
	}
	to := pullSource(wf)
	if to == "" || !follows(wf, it.Type, it.Status, to) {
		return nil, fmt.Errorf("%s is %s, and the workflow has no move from there back to where a story is pulled from: it would keep its lane until the date", it.ID, it.Status)
	}
	if err := PermitMove(wf, it, to, m); err != nil {
		return nil, err
	}
	return r.TransitionChecked(it, to, by, "", now, false, checks)
}
