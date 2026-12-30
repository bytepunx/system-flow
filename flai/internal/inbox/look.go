package inbox

import (
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Look is an agent's last look at its inbox, as its cursor records it: when
// it was, and the changes stamped with that very second that it reported.
type Look struct {
	At   time.Time // to the second
	keys map[string]bool
}

// LastLook is agent's last look at its inbox in repo, by inbox,
// wait_for_events, or task_done, for flai serve to tell what an ended run of
// it had read (ADR-0412). It only reads the cursor, so what the agent is
// told next stays the same. ok is false when no look is on record: agent has
// no name or no cursor, or its cursor is damaged or names no time.
func LastLook(repo *workitem.Repo, agent string) (look Look, ok bool) {
	if agent == "" {
		return Look{}, false
	}
	cur := loadCursor(cursorPath(repo, agent))
	if !cur.known {
		return Look{}, false
	}
	at, err := time.Parse(workitem.TimeFormat, cur.Seen)
	if err != nil {
		return Look{}, false
	}
	return Look{At: at, keys: cur.Keys}, true
}

// PassedReply reports whether the look came after the reply written at at on
// thread, which awaits the agent: in a later second, or in the same one with
// the reply among what it reported.
func (l Look) PassedReply(thread string, at time.Time) bool {
	at = at.UTC().Truncate(time.Second)
	if !l.At.Equal(at) {
		return l.At.After(at)
	}
	return l.keys[workitem.Change{ID: thread, Kind: Thread, To: "you", At: at.Format(workitem.TimeFormat)}.Key()]
}
