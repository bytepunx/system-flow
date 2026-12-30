package hostapi

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

func init() {
	coverWrites(writeCover{
		table: checksStateSpecs,
		good: map[string]goodCall{
			// S-1040: the host-wide checks moved into the projects named, or the request's, and removed
			"settings.checks_move":  {`{"to":["/home/me/git/blog","/home/me/git/shop"],` + rid + `}`, "serve checks move --to=/home/me/git/blog --to=/home/me/git/shop --json", ""},
			"settings.checks_clear": {`{` + rid + `}`, "serve checks clear --host-wide --json", ""},
		},
		refused: map[string][]string{
			// S-1040: a root that is not absolute or not one line, roots not a list, and no request ID; clear takes no params
			"settings.checks_move":  {`{"to":["blog"],` + rid + `}`, `{"to":["/a","./b"],` + rid + `}`, `{"to":["/a\n--help"],` + rid + `}`, `{"to":["/a\u0000"],` + rid + `}`, `{"to":"/home/me/git/blog",` + rid + `}`, `{"to":["/home/me/git/blog"]}`},
			"settings.checks_clear": {`"--force"`, `["--host-wide"]`, `{}`},
		},
	})
}

// S-1040: settings.checks_move moves the host-wide checks into the projects
// it names, or into the project the request arrives through when it names
// none, and settings.checks_clear removes them, each running flai serve
// checks in the project's main checkout and journalled with the command it
// ran.
func TestTheHostWideChecksAreMovedAndCleared(t *testing.T) {
	p, other := harbour(t), harbour(t)
	var journal []Entry
	rec := &recorder{ran: Ran{Stdout: []byte(`{"host_wide_removed":true}`)}}
	m := writeMethods(rec.run, time.Now, Host{
		Enabled: func(a, _ string) bool { return a == ActionSettings },
		Record:  func(e Entry) { journal = append(journal, e) },
	})
	for i, c := range []struct{ name, method, params, want, said string }{
		{"a move to a root given", "settings.checks_move", fmt.Sprintf(`{"to":[%q]`, other.Root),
			"serve checks move --to=" + other.Root + " --json", "flai serve checks move --to=" + other.Root},
		{"a move with no root", "settings.checks_move", `{"to":[]`,
			"serve checks move --to=" + p.Root + " --json", "flai serve checks move --to=<this project's main checkout>"},
		{"a move with to left out", "settings.checks_move", `{`,
			"serve checks move --to=" + p.Root + " --json", "flai serve checks move --to=<this project's main checkout>"},
		{"a clear", "settings.checks_clear", `{`, "serve checks clear --host-wide --json", "flai serve checks clear --host-wide"},
	} {
		n, j := len(rec.runs), len(journal)
		sep := ","
		if strings.HasSuffix(c.params, "{") {
			sep = ""
		}
		if _, e := m[c.method](context.Background(), p, json.RawMessage(fmt.Sprintf(`%s%s"request_id":"req-%08d"}`, c.params, sep, 901+i))); e != nil {
			t.Fatalf("%s: %+v", c.name, e)
		}
		if len(rec.runs) != n+1 {
			t.Fatalf("%s ran nothing", c.name)
		}
		if got := strings.Join(rec.runs[n].Args, " "); got != c.want || rec.runs[n].Dir != p.Root {
			t.Errorf("%s ran %q in %s, want %q in %s", c.name, got, rec.runs[n].Dir, c.want, p.Root)
		}
		if len(journal) != j+1 || journal[j].Action != ActionSettings || journal[j].Outcome != "done" || journal[j].Detail != c.said || journal[j].Root != p.Root {
			t.Errorf("%s journalled %+v, want done with %q", c.name, journal[j:], c.said)
		}
	}
}

// S-1040: a root that is not an absolute path on one line is refused before
// anything runs, and flai's own refusal of a move, a root that is not a
// system-flow checkout or no host-wide list to move, is answered as a rule
// with its reason.
func TestAMoveOfTheHostWideChecksIsRefused(t *testing.T) {
	p := harbour(t)
	rec := &recorder{}
	m := writeMethods(rec.run, time.Now, Host{Enabled: func(a, _ string) bool { return a == ActionSettings }})["settings.checks_move"]
	for i, to := range []string{`["blog"]`, `["../blog"]`, `["/home/me/git/blog","git/shop"]`, `["/home/me/git\tblog"]`, `[""]`} {
		_, e := m(context.Background(), p, json.RawMessage(fmt.Sprintf(`{"to":%s,"request_id":"req-%08d"}`, to, 921+i)))
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "is not an absolute path on one line") {
			t.Errorf("to %s: %+v", to, e)
		}
	}
	if len(rec.runs) != 0 {
		t.Errorf("a refused root ran %v", rec.runs)
	}
	refusal := "/home/me/git/blog is not a system-flow project's checkout: its system-flow.yaml is missing; nothing is moved"
	rec.ran = Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": refusal}}}
	_, e := m(context.Background(), p, json.RawMessage(`{"to":["/home/me/git/blog"],"request_id":"req-00000931"}`))
	if e == nil || e.Code != Rule || e.Message != refusal {
		t.Errorf("flai's refusal of the move answered %+v, want a rule saying %q", e, refusal)
	}
}

// S-1040: each write of the host-wide checks needs the settings action on for
// every project: refused while it is off, naming settings, and while it is on
// for this project alone, naming the command that turns it on everywhere; and
// nothing runs.
func TestTheHostWideChecksAreRefusedWhileSettingsIsOff(t *testing.T) {
	p := harbour(t)
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	for k, h := range []struct {
		name, says string
		on         func(a, root string) bool
	}{
		{"settings off", "flai serve enable settings", func(string, string) bool { return false }},
		{"settings on for this project alone", "--all-projects", func(a, root string) bool { return a == ActionSettings && root == p.Root }},
	} {
		m := writeMethods(rec.run, time.Now, Host{Enabled: h.on})
		for i, c := range []struct{ method, params string }{
			{"settings.checks_move", `{"to":["/home/me/git/blog"],`},
			{"settings.checks_clear", `{`},
		} {
			_, e := m[c.method](context.Background(), p, json.RawMessage(fmt.Sprintf(`%s"request_id":"req-%08d"}`, c.params, 941+10*k+i)))
			if e == nil || e.Code != Disabled || !strings.Contains(e.Message, h.says) || !strings.Contains(e.Message, `"`+ActionSettings+`"`) {
				t.Errorf("%s with %s: %+v, want it refused saying %q", c.method, h.name, e, h.says)
			}
		}
	}
	if len(rec.runs) != 0 {
		t.Errorf("a refused write ran %v", rec.runs)
	}
}
