package threads

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// A permission thread is the one flai opens to ask an owner whether an agent
// may write a protected path (ADR-0097, ask.Asker.Hold). A word on it lets a
// write through, so a recommendation there says which word it recommends, and
// the owner's confirmation takes that word as their answer (ADR-0420).

// PermissionAnswer is what the first word of an entry on a permission thread
// says of the write.
type PermissionAnswer int

const (
	// NoPermissionAnswer is a first word that neither allows nor refuses.
	NoPermissionAnswer PermissionAnswer = iota
	// Allows is a first word that lets the write through.
	Allows
	// Refuses is a first word that refuses it.
	Refuses
)

var (
	allowWords  = []string{"allow", "yes", "approve", "approved", "ok"}
	refuseWords = []string{"refuse", "deny", "no"}

	// permissionTitle is the title of a permission thread, the tool in its
	// first group.
	permissionTitle = regexp.MustCompile(`^Allow (\S+) .+\?$`)
)

// ReadPermission reads the first word of text as an answer on a permission
// thread, whatever its case, the punctuation after it, and the code or bold
// marks around it.
func ReadPermission(text string) PermissionAnswer {
	words := strings.Fields(strings.ToLower(text))
	if len(words) == 0 {
		return NoPermissionAnswer
	}
	word := strings.TrimRight(strings.TrimLeft(words[0], "`*_"), "`*_.,;:!?")
	switch {
	case slices.Contains(allowWords, word):
		return Allows
	case slices.Contains(refuseWords, word):
		return Refuses
	}
	return NoPermissionAnswer
}

// AsksPermission reports whether the thread asks an owner to let an agent
// write a protected path: its title is "Allow <tool> <path>?" and its opening
// entry begins as the request does, "<opener> asks to <tool> `".
func (th *Thread) AsksPermission() bool {
	m := permissionTitle.FindStringSubmatch(th.Title)
	es := th.Entries()
	return m != nil && len(es) > 0 && strings.HasPrefix(es[0].Text, fmt.Sprintf("%s asks to %s `", es[0].Author, m[1]))
}

// checkPermissionRecommendation refuses a recommendation on a permission
// thread that begins with neither allow nor refuse.
func checkPermissionRecommendation(th *Thread, text string) error {
	if !th.AsksPermission() || ReadPermission(text) != NoPermissionAnswer {
		return nil
	}
	return fmt.Errorf("%s asks the owner to allow a write: begin a recommendation on it with `allow` or `refuse`, since the owner's confirmation takes its first word as their answer", th.ID)
}

// OpensConfirming reports whether the entry opens as a confirmation Confirm
// or ConfirmByTimeout wrote. An entry that only joins or quotes one further
// down does not.
func (e Entry) OpensConfirming() bool { return strings.HasPrefix(e.Text, confirmPrefix) }

// ConfirmedRecommendation is the recommendation that the entry at index
// confirmation confirms, the one of the time and author it names, among the
// entries from index from up to it; false when there is none. An opening
// entry can show content whose lines read as entries: from leaves them out.
func ConfirmedRecommendation(entries []Entry, from, confirmation int) (Entry, bool) {
	line, _, _ := strings.Cut(entries[confirmation].Text, "\n")
	for i := confirmation - 1; i >= from; i-- {
		e := entries[i]
		names := confirmPrefix + e.At + " " + e.Author
		if e.Recommendation && (line == names+"." || strings.HasPrefix(line, names+" after ")) {
			return e, true
		}
	}
	return Entry{}, false
}
