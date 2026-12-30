package hostapi

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

func init() {
	coverWrites(writeCover{
		table: usageSpecs,
		good: map[string]goodCall{
			// S-1044: every story's agent usage measured from flai serve's logs and written
			"usage.measure": {`{` + rid + `}`, "serve agent usage --all --write --json", ""},
		},
		refused: map[string][]string{
			// S-1044: usage.measure's params are an object, and it needs a request ID
			"usage.measure": {`"--force"`, `["--all"]`, `{}`},
		},
	})
}

// S-1044: usage.measure is refused while the agent host action is off,
// before anything runs, journalled as disabled, and its run record ends
// disabled.
func TestUsageMeasureIsRefusedWhileTheAgentActionIsOff(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	host := Host{
		Requests: inMemory(),
		Enabled:  func(string, string) bool { return false },
		Record:   func(e Entry) { journal = append(journal, e) },
	}
	rec := &recorder{ran: Ran{Stdout: []byte(`[]`)}}
	m := writeMethods(rec.run, time.Now, host)
	_, e := m["usage.measure"](context.Background(), p, json.RawMessage(`{`+rid+`}`))
	if e == nil || e.Code != Disabled || !strings.Contains(e.Message, EnableCommand(ActionAgent)) || len(rec.runs) != 0 {
		t.Fatalf("usage.measure with the agent action off: error %+v, ran %d command(s)", e, len(rec.runs))
	}
	if len(journal) != 1 || journal[0].Method != "usage.measure" || journal[0].Action != ActionAgent || journal[0].Outcome != "disabled" {
		t.Errorf("the refusal is journalled as disabled under %s: %+v", ActionAgent, journal)
	}
	if a, e := runStatusAsk(t, m, p, "req-00000001"); e != nil || a.State != RunEnded || a.Outcome != "disabled" {
		t.Errorf("run.status of the refused measure: %+v %+v", a, e)
	}
}

// S-1044: with the agent host action on, usage.measure runs flai serve agent
// usage --all --write in the project, on a context of its own that the
// request's connection dying does not cancel, keeps a run record that says
// running while it runs and ended, with the journal's line, once it ends.
func TestUsageMeasureRunsDetachedAndRecordsItsRun(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	host := Host{
		Requests: inMemory(),
		Enabled:  func(action, _ string) bool { return action == ActionAgent },
		Record:   func(e Entry) { journal = append(journal, e) },
	}
	const measured = `[{"story":"S-0001","logs":["a.jsonl"],"tasks":{},"changed":["S-0001","T-0001","E-0001"]},` +
		`{"story":"S-0002","logs":["b.jsonl"],"tasks":{},"changed":["S-0002","E-0001"],"unread":[{"log":"b.jsonl","provider":"openrouter","reason":"no key"}]},` +
		`{"story":"S-0003","logs":[],"tasks":{},"changed":[]}]`
	parent, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	var m map[string]channel.Method
	var runs []Run
	var during runStatusAnswer
	var duringErr *channel.Error
	run := func(ctx context.Context, r Run) (Ran, error) {
		runs = append(runs, r)
		cancel() // the page that asked is closed
		if ctx.Err() != nil {
			t.Error("the measure's context ended with the request's")
		}
		during, duringErr = runStatusAsk(t, m, p, "req-00000001")
		return Ran{Stdout: []byte(measured)}, nil
	}
	m = writeMethods(run, time.Now, host)
	res, e := m["usage.measure"](parent, p, json.RawMessage(`{`+rid+`}`))
	if e != nil {
		t.Fatalf("usage.measure: %+v", e)
	}
	if len(runs) != 1 || strings.Join(runs[0].Args, " ") != "serve agent usage --all --write --json" || runs[0].Dir != p.Root {
		t.Fatalf("usage.measure ran %+v, want serve agent usage --all --write --json in %s", runs, p.Root)
	}
	if w := res.(Written); string(w.Data) != measured {
		t.Errorf("usage.measure answered %s, want what flai measured", w.Data)
	}
	if duringErr != nil || during.State != RunRunning || during.Method != "usage.measure" || during.Started == "" || during.Ended != "" {
		t.Errorf("run.status while it ran: %+v %+v", during, duringErr)
	}
	const said = "measured 3 stories from flai serve's logs; usage written to 4 items; 1 run through a provider whose gateway did not say what it charged, asked again next time"
	after, e := runStatusAsk(t, m, p, "req-00000001")
	if e != nil || after.State != RunEnded || after.Outcome != "done" || after.Detail != said || after.Started != during.Started || after.Ended == "" {
		t.Errorf("run.status after it ended: %+v %+v, want done with %q", after, e, said)
	}
	if len(journal) != 1 || journal[0].Action != ActionAgent || journal[0].Outcome != "done" || journal[0].Detail != said {
		t.Errorf("journalled %+v, want done under %s with %q", journal, ActionAgent, said)
	}
}

// S-1044: the journal says what a measure did: one that found every item
// saying what the logs do already is done, writing nothing; one flai could
// not run fails with its words.
func TestUsageMeasureSaysWhatItMeasured(t *testing.T) {
	for _, c := range []struct {
		name, out, outcome, detail string
		err                        *channel.Error
	}{
		{"one story, one item", `[{"story":"S-0001","logs":["a"],"changed":["S-0001"]}]`, "done", "measured 1 story from flai serve's logs; usage written to 1 item", nil},
		{"nothing written", `[{"story":"S-0001","logs":["a"],"changed":[]},{"story":"S-0002","logs":["b"],"changed":null}]`, "done",
			"measured 2 stories from flai serve's logs; every item said so already, nothing written", nil},
		{"failed", ``, "failed", "measuring S-0001: open the log", &channel.Error{Code: channel.CodeInternal, Message: "measuring S-0001: open the log"}},
	} {
		var res any
		if c.err == nil {
			res = Written{Data: json.RawMessage(c.out)}
		}
		outcome, detail := describeUsageMeasure(res, c.err)
		if outcome != c.outcome || detail != c.detail {
			t.Errorf("%s: %q, %q; want %q, %q", c.name, outcome, detail, c.outcome, c.detail)
		}
	}
	if sp := usageSpecs()["usage.measure"]; sp.action != ActionAgent || sp.reads || sp.detachTimeout < 10*time.Minute || !slices.Contains(detachedWrites(), "usage.measure") {
		t.Errorf("usage.measure is a detached write under the agent action: %+v", sp)
	}
}
