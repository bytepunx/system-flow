package hostapi

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// describeRan is a run of flai that exited 0 having printed stdout and logged
// one error event per line of errs.
func describeRan(stdout string, errs ...string) Ran {
	ran := Ran{Stdout: []byte(stdout)}
	for _, e := range errs {
		ran.Events = append(ran.Events, map[string]any{"level": "ERROR", "msg": "failed", "err": e})
	}
	return ran
}

// describeWritten is what the host API makes of ran before a judge reads it.
func describeWritten(t *testing.T, ran Ran) Written {
	t.Helper()
	res, e := outcome(ran, nil, nil)
	if e != nil {
		t.Fatalf("outcome refused: %v", e)
	}
	w, ok := res.(Written)
	if !ok {
		t.Fatalf("outcome answered %T, not Written", res)
	}
	return w
}

// S-1035 criterion 3: an answer of flai test's or flai verify's the host API
// cannot read is refused with the command's standard error, not with a
// command to run on the host.
func TestDescribeUnreadAnswerCarriesStderr(t *testing.T) {
	judges := map[string]func(Written) *channel.Error{
		"testResult":   testResult,
		"verifyResult": verifyResult,
		"verifyStored": verifyStored,
	}
	for name, judge := range judges {
		t.Run(name, func(t *testing.T) {
			w := describeWritten(t, describeRan(`"not an object"`, "open flai.yaml: no such file", "tier unit: exit 2"))
			e := judge(w)
			if e == nil {
				t.Fatal("an answer that is not an object passed")
			}
			if e.Code != channel.CodeInternal {
				t.Errorf("code %d, want %d", e.Code, channel.CodeInternal)
			}
			if !strings.Contains(e.Message, "open flai.yaml: no such file\ntier unit: exit 2") {
				t.Errorf("message %q does not carry the standard error", e.Message)
			}
			if strings.Contains(e.Message, "on the host") || strings.Contains(e.Message, "--json") {
				t.Errorf("message %q still sends the operator to a shell", e.Message)
			}
		})
	}
}

// The standard error a refusal carries is the tail stderrOf keeps: at most
// stderrMax bytes, ending where the command's last line did.
func TestDescribeUnreadAnswerStderrIsBounded(t *testing.T) {
	long := strings.Repeat("é", stderrMax) // two bytes each: twice the bound
	w := describeWritten(t, describeRan("", "first line, which the cut drops", long, "the last line"))
	e := testResult(Written{Data: []byte("[]"), stderr: w.stderr})
	if e == nil {
		t.Fatal("an answer that is not an object passed")
	}
	_, tail, ok := strings.Cut(e.Message, "standard error:\n")
	if !ok {
		t.Fatalf("message %q does not carry the standard error", e.Message)
	}
	if len(tail) > stderrMax {
		t.Errorf("standard error is %d bytes, over the bound %d", len(tail), stderrMax)
	}
	if !strings.HasSuffix(tail, "\nthe last line") {
		t.Errorf("standard error does not keep the tail: ends %q", tail[max(0, len(tail)-40):])
	}
	if strings.Contains(tail, "first line") {
		t.Error("standard error keeps the head the bound cuts")
	}
	if !strings.HasPrefix(tail, "é") {
		t.Errorf("standard error is not cut on a whole character: starts %q", tail[:4])
	}
}

// A command that wrote nothing on standard error is refused saying so, still
// without sending the operator to the host.
func TestDescribeUnreadAnswerWithoutStderr(t *testing.T) {
	w := describeWritten(t, describeRan(""))
	for name, e := range map[string]*channel.Error{
		"testResult":   testResult(w),
		"verifyResult": verifyResult(w),
		"verifyStored": verifyStored(Written{Data: []byte(`"x"`)}),
	} {
		if e == nil {
			t.Fatalf("%s: an answer that is not an object passed", name)
		}
		if !strings.Contains(e.Message, "wrote nothing on standard error") {
			t.Errorf("%s: message %q does not say the standard error was empty", name, e.Message)
		}
		if strings.Contains(e.Message, "on the host") {
			t.Errorf("%s: message %q sends the operator to the host", name, e.Message)
		}
	}
}

// refusalActionsT4499 are the actions e's data names, served or as flai
// wrote them, without what serving adds; none when its data names none.
func refusalActionsT4499(t *testing.T, e *channel.Error) []actions.Action {
	t.Helper()
	if e == nil {
		t.Fatal("no refusal")
	}
	data, _ := e.Data.(map[string]any)
	if data["actions"] == nil {
		return nil
	}
	raw, err := json.Marshal(data["actions"])
	if err != nil {
		t.Fatal(err)
	}
	var acts []actions.Action
	if err := json.Unmarshal(raw, &acts); err != nil {
		t.Fatalf("%q's actions do not decode: %v\n%s", e.Message, err, raw)
	}
	return acts
}

// B27, ADR-0402: the refusal of a story with no worktree, which test.run,
// doc.show, doc.save, file.get, and file.save share, carries Open the
// narrative for the story beside words that keep flai stream open; an item
// that is not a story, whose worktree flai stream open does not open,
// carries none.
func TestDescribeWorktreeDirOfAStoryWithNoWorktreeCarriesOpenTheNarrative(t *testing.T) {
	p := shipyardStories(t)
	_, e := worktreeDir(p, "S-0003", "leave id out to run in the main checkout")
	if e == nil || e.Code != channel.CodeInvalidParams || e.Message != "S-0003 has no worktree; open it with flai stream open S-0003 on the host, or leave id out to run in the main checkout" {
		t.Fatalf("a story with no worktree: %+v", e)
	}
	if got := refusalActionsT4499(t, e); !reflect.DeepEqual(got, []actions.Action{actions.OpenNarrative("S-0003")}) {
		t.Errorf("a story with no worktree carries %+v, want Open the narrative for S-0003 alone", got)
	}
	if _, e := worktreeDir(p, "T-0001", "leave id out"); e == nil || !strings.Contains(e.Message, "T-0001 has no worktree") || e.Data != nil {
		t.Errorf("a task with no worktree is refused with no action: %+v", e)
	}
	if dir, e := worktreeDir(p, "S-0001", "leave id out"); e != nil || dir == p.Root {
		t.Errorf("a story with a worktree: %q %+v", dir, e)
	}

	// it reaches the refusal the method answers the dashboard with
	host := Host{Enabled: func(string, string) bool { return true }, Record: func(Entry) {}}
	for _, m := range []struct{ method, params string }{
		{"test.run", `{"id":"S-0003",` + rid + `}`},
		{"doc.show", `{"story":"S-0003","path":"design/system/overview.md"}`},
	} {
		e := ask(t, host, p, m.method, m.params, nil)
		if e == nil || !strings.Contains(e.Message, "open it with flai stream open S-0003") {
			t.Errorf("%s: %+v", m.method, e)
			continue
		}
		if got := refusalActionsT4499(t, e); !reflect.DeepEqual(got, []actions.Action{actions.OpenNarrative("S-0003")}) {
			t.Errorf("%s carries %+v, want Open the narrative for S-0003 alone", m.method, got)
		}
	}
}
