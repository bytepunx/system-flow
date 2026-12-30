package hostapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// maxBudgetKey is the longest provider key budget.clear takes, in bytes.
const maxBudgetKey = 256

func init() { registerWrites(fixedTable(budgetSpecs)) }

// budgetSpecs are the writes on the host's budget states (S-1039).
// budget.clear clears the hold of one provider key, or of every one when
// none is given, as flai serve budget clear does. A budget state holds starts
// on every project the host serves, so it needs the settings host action on
// for every project, as the host-wide settings do. flai exits 1 refusing a
// key that names no state, naming those there are: it is answered as a rule,
// with flai's reason.
func budgetSpecs() map[string]spec {
	return map[string]spec{
		"budget.clear": asRule(spec{action: ActionSettings, hostwide: true, describe: describeBudgetClear, build: budgetClear}),
	}
}

// budgetClear is budget.clear's command line: flai serve budget clear with
// the provider's key, or with none to clear every state. The key becomes one
// argument, so it is checked first: one line of text, with no control
// character, no leading dash, and at most maxBudgetKey bytes. A key may hold
// a space, such as claude-code meclod. A provider that is empty once trimmed
// is none.
func budgetClear(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[struct {
		Provider string `json:"provider"`
	}](raw)
	if e != nil {
		return nil, "", e
	}
	args := []string{"serve", "budget", "clear"}
	key := strings.TrimSpace(in.Provider)
	if key == "" {
		return args, "", nil
	}
	switch {
	case strings.ContainsFunc(key, unicode.IsControl):
		return nil, "", bad("provider %q holds a control character: give the key flai serve budget lists, such as claude-code meclod", key)
	case strings.HasPrefix(key, "-"):
		return nil, "", bad("provider %q starts with a dash, so it would read as a flag: give the key flai serve budget lists, such as claude-code meclod", key)
	case len(key) > maxBudgetKey:
		return nil, "", bad("provider is %d bytes, longer than any key flai serve budget lists (%d at most)", len(key), maxBudgetKey)
	}
	return append(args, key), "", nil
}

// describeBudgetClear says for the journal what budget.clear cleared, read
// from flai serve budget clear's answer: the hold on one key, how many holds
// and on which keys, or that none was set. A refusal, such as a key that
// names no state, is "refused" with flai's reason.
func describeBudgetClear(res any, err *channel.Error) (outcome, detail string) {
	if err != nil && err.Code == Rule {
		return "refused", err.Message
	}
	if err != nil {
		return "failed", err.Message
	}
	w, _ := res.(Written)
	var said struct {
		Removed []struct {
			Provider string `json:"provider"`
		} `json:"removed"`
		Unread string `json:"unread"`
	}
	_ = json.Unmarshal(w.Data, &said) // an answer of another shape clears nothing it can name
	keys := make([]string, 0, len(said.Removed))
	for _, b := range said.Removed {
		keys = append(keys, b.Provider)
	}
	switch {
	case said.Unread != "":
		return "done", "replaced the budget state that did not parse (" + said.Unread + ") with none; no hold remains"
	case len(keys) == 0:
		return "done", "no hold to clear"
	case len(keys) == 1:
		return "done", "cleared the hold on " + keys[0]
	}
	return "done", fmt.Sprintf("cleared %d holds: %s", len(keys), strings.Join(keys, ", "))
}
