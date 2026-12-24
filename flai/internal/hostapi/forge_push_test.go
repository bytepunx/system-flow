package hostapi

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// underPullRequest is p with acceptance.mode: pull-request added to its
// manifest.
func underPullRequest(t *testing.T, p channel.Project) channel.Project {
	t.Helper()
	path := filepath.Join(p.Root, "system-flow.yaml")
	m, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(m, "acceptance:\n  mode: pull-request\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// forgePushCall calls forge.push in p with params and the request ID n, on a
// host with the forge host action on or off, flai answering ran, and gives
// what ran, the answer, and the journal.
func forgePushCall(t *testing.T, p channel.Project, on bool, ran Ran, params string, n int) (*recorder, any, *channel.Error, []Entry) {
	t.Helper()
	var journal []Entry
	rec := &recorder{ran: ran}
	m := writeMethods(rec.run, time.Now, Host{
		Enabled: func(a, root string) bool { return on && a == ActionForge && root == p.Root },
		Record:  func(e Entry) { journal = append(journal, e) },
	})["forge.push"]
	sep := ","
	if params == "{" {
		sep = ""
	}
	res, e := m(context.Background(), p, json.RawMessage(fmt.Sprintf(`%s%s"request_id":"req-%08d"}`, params, sep, n)))
	return rec, res, e, journal
}

// S-1042: forge.push runs flai forge push for the story in the project's main
// checkout under pull-request acceptance with the forge host action on,
// answers the state it prints, and is journalled under forge with what it did.
func TestForgePushPushesAStorysBranch(t *testing.T) {
	p := underPullRequest(t, harbour(t))
	state := `{"story":"S-0001","outcome":"pushed","at":"2026-12-24T10:00:00Z","last_pushed":"abc1234","pull_request":7,"url":"https://github.com/o/r/pull/7","request":"opened"}`
	rec, res, e, journal := forgePushCall(t, p, true, Ran{Stdout: []byte(state)}, `{"id":"S-0001"`, 1001)
	if e != nil {
		t.Fatalf("a push under pull-request acceptance with forge on: %+v", e)
	}
	if len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != "forge push S-0001 --json" || rec.runs[0].Dir != p.Root {
		t.Fatalf("ran %+v, want flai forge push S-0001 --json in %s", rec.runs, p.Root)
	}
	if w, ok := res.(Written); !ok || string(w.Data) != state {
		t.Errorf("answered %#v, want the state flai printed", res)
	}
	if len(journal) != 1 || journal[0].Action != ActionForge || journal[0].Outcome != "done" || journal[0].Detail != "pushed S-0001; pull request #7 opened" {
		t.Errorf("journalled %+v, want done under forge with the push and its pull request", journal)
	}
	_, _, _, journal = forgePushCall(t, p, true, Ran{Stdout: []byte(`{"story":"S-0001","outcome":"up-to-date","pull_request":7,"request":"unchanged"}`)}, `{"id":"S-0001"`, 1002)
	if len(journal) != 1 || journal[0].Detail != "origin had S-0001's branch already; pull request #7 unchanged" {
		t.Errorf("an up-to-date push journalled %+v", journal)
	}
}

// S-1042: flai forge push's exit 1, a push it skipped or one that failed, is
// answered as a rule with flai's reason and the state it printed as data, the
// skipped one journalled as refused and the failed one as failed.
func TestForgePushSkippedOrFailedIsARule(t *testing.T) {
	p := underPullRequest(t, harbour(t))
	for i, c := range []struct{ outcome, reason, journalled string }{
		{"skipped", "S-0001 is ready, not in review: flai pushes a story's branch and opens its pull request once the story is in review", "refused"},
		{"failed", "git push origin story/S-0001 failed: rejected; fetch and push again", "failed"},
	} {
		ran := Ran{Exit: 1,
			Stdout: fmt.Appendf(nil, `{"story":"S-0001","outcome":%q,"reason":%q,"at":"2026-12-24T10:00:00Z"}`, c.outcome, c.reason),
			Events: []map[string]any{{"level": "FATAL", "err": c.reason}}}
		_, res, e, journal := forgePushCall(t, p, true, ran, `{"id":"S-0001"`, 1011+i)
		if res != nil || e == nil || e.Code != Rule || e.Message != c.reason {
			t.Fatalf("a %s push answered %#v, %+v, want a rule saying %q", c.outcome, res, e, c.reason)
		}
		if data, _ := e.Data.(map[string]any); data["outcome"] != c.outcome {
			t.Errorf("a %s push's refusal carries %+v, want the state flai printed", c.outcome, e.Data)
		}
		if len(journal) != 1 || journal[0].Action != ActionForge || journal[0].Outcome != c.journalled || journal[0].Detail != c.reason {
			t.Errorf("a %s push journalled %+v, want %s with its reason", c.outcome, journal, c.journalled)
		}
	}
}

// S-1042: a project under local acceptance is refused as a rule naming
// acceptance.mode, with the forge host action on, and nothing runs.
func TestForgePushUnderLocalAcceptanceIsRefused(t *testing.T) {
	p := harbour(t)
	rec, _, e, _ := forgePushCall(t, p, true, Ran{Stdout: []byte(`{}`)}, `{"id":"S-0001"`, 1021)
	if e == nil || e.Code != Rule || !strings.Contains(e.Message, "acceptance.mode is local") || !strings.Contains(e.Message, "acceptance.mode: pull-request") {
		t.Errorf("under local acceptance: %+v, want a rule naming acceptance.mode", e)
	}
	if len(rec.runs) != 0 {
		t.Errorf("a refused push ran %v", rec.runs)
	}
}

// S-1042: what is not a story's ID is refused before anything runs.
func TestForgePushRefusesWhatIsNotAStory(t *testing.T) {
	p := underPullRequest(t, harbour(t))
	for i, params := range []string{`{`, `{"id":""`, `{"id":"T-0001"`, `{"id":"E-0001"`, `{"id":"--force"`, `{"id":"S-0001 S-0002"`, `{"id":7`} {
		rec, _, e, _ := forgePushCall(t, p, true, Ran{Stdout: []byte(`{}`)}, params, 1031+i)
		if e == nil || e.Code != channel.CodeInvalidParams || len(rec.runs) != 0 {
			t.Errorf("%s}: %+v, ran %d command(s)", params, e, len(rec.runs))
		}
	}
}

// S-1042: while the forge host action is off, forge.push is refused naming
// it and what turns it on, journalled as disabled, and nothing runs.
func TestForgePushIsRefusedWhileForgeIsOff(t *testing.T) {
	p := underPullRequest(t, harbour(t))
	rec, _, e, journal := forgePushCall(t, p, false, Ran{Stdout: []byte(`{}`)}, `{"id":"S-0001"`, 1041)
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, `"`+ActionForge+`"`) || !strings.Contains(e.Message, "flai serve enable forge") {
		t.Errorf("with forge off: %+v, want it refused naming forge", e)
	}
	if len(rec.runs) != 0 {
		t.Errorf("a refused push ran %v", rec.runs)
	}
	if len(journal) != 1 || journal[0].Action != ActionForge || journal[0].Outcome != "disabled" {
		t.Errorf("journalled %+v, want disabled under forge", journal)
	}
}
