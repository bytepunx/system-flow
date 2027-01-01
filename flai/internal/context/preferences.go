package context

import (
	"fmt"

	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/topics"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// PreferencesReason is the reason the delegate's pack gives for the record
// of the operator's standing preferences, which it loads whole.
const PreferencesReason = "the operator's standing preferences, which you decide by (ADR-0433 §9)"

// loadPreferences is the record of the operator's standing preferences as
// the delegate's pack loads it (ADR-0433 §9), and the header's line on it:
// the document whole but for the struck entries, and how many entries apply.
// A record with a problem is loaded as the file stands, with what is wrong in
// the line, so that the delegate does not decide as if there were none. The
// document is nil when the record cannot be read, which the line says, and
// both are empty for a project without one.
func loadPreferences(repo *workitem.Repo) (*Doc, string) {
	rec, err := preferences.Read(repo)
	if err != nil {
		return nil, fmt.Sprintf("preferences: %v, so this pack holds none of them; they may still rule on what you decide, so do not write that none covers it\n", err)
	}
	if !rec.Exists {
		return nil, ""
	}
	text, line := rec.Applying(), fmt.Sprintf("preferences: %d of the operator's standing preferences apply, each whole below, in %s\n", len(rec.Entries), rec.Path)
	if n := len(rec.Problems); n > 0 {
		text = rec.Text
		line = fmt.Sprintf("preferences: %s has %d problem(s), so it is below as the file stands, and what is under Struck does not apply; an entry with a problem cannot be cited:\n", rec.Path, n)
		for _, p := range rec.Problems {
			line += "  " + p.String() + "\n"
		}
	}
	d, err := ParseDoc(rec.Path, KindSystem, text)
	if err != nil {
		// Front matter that does not parse is no reason to go without the rules.
		d = &Doc{Path: rec.Path, Kind: KindSystem, Title: "The operator's standing preferences", Raw: text, Sections: []topics.Section{{Line: 1, Text: text}}}
	}
	return d, line
}
