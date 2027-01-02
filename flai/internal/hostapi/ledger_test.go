package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/ledger"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// decidedAt is when ledgerProject's first decisions were made.
const decidedAt = "2026-09-20T10:00:00Z"

func init() {
	coverWrites(writeCover{
		table: overruleSpecs,
		good: map[string]goodCall{
			"thread.overrule": {`{"id":"TH-0001","answer":" Ten\nmetres. ","decision":"` + decidedAt + `","preference":"Dredge\n deep","applies":" Depths ",` + rid + `}`,
				"thread overrule TH-0001 --by=olive --decision=" + decidedAt + " --preference=Dredge deep --applies=Depths --json -- Ten\nmetres.", ""},
		},
		refused: map[string][]string{
			"thread.overrule": {
				`{"answer":"No.","decision":"` + decidedAt + `",` + rid + `}`, `{"id":"--help","answer":"No.","decision":"` + decidedAt + `",` + rid + `}`, `{"id":"S-0001","answer":"No.","decision":"` + decidedAt + `",` + rid + `}`,
				`{"id":"TH-0001","decision":"` + decidedAt + `",` + rid + `}`, `{"id":"TH-0001","answer":" \n ","decision":"` + decidedAt + `",` + rid + `}`, `{"id":"TH-0001","answer":["No."],"decision":"` + decidedAt + `",` + rid + `}`,
				`{"id":"TH-0001","answer":"No.",` + rid + `}`, `{"id":"TH-0001","answer":"No.","decision":"",` + rid + `}`, `{"id":"TH-0001","answer":"No.","decision":"--dry-run",` + rid + `}`,
				`{"id":"TH-0001","answer":"No.","decision":"2026-09-20",` + rid + `}`, `{"id":"TH-0001","answer":"No.","decision":"` + decidedAt + ` --json",` + rid + `}`,
				`{"id":"TH-0001","answer":"No.","decision":"` + decidedAt + `","applies":"always",` + rid + `}`, `{"id":"TH-0001","answer":"No.","decision":"` + decidedAt + `","applies":"always","preference":" ",` + rid + `}`,
				`["TH-0001"]`, `{"id":"TH-0001","answer":"No.","decision":"` + decidedAt + `"}`,
			},
		},
	})
}

func init() {
	coverWrites(writeCover{
		table: strikeSpecs,
		good: map[string]goodCall{
			"preference.strike": {`{"id":"p-3","reason":" no\nlonger so ",` + rid + `}`, "preference strike --reason=no longer so --json -- P-03", ""},
		},
		refused: map[string][]string{
			"preference.strike": {`{` + rid + `}`, `{"id":"--help",` + rid + `}`, `{"id":"P-3 --no-commit",` + rid + `}`, `{"id":"TH-0001",` + rid + `}`, `{"id":"P-0",` + rid + `}`, `{"id":"P-01","reason":["x"],` + rid + `}`, `{"id":"P-01"}`},
		},
	})
}

// ledgerProject is withStoryInProgress with threads the delegate was given:
// TH-0002 and TH-0003 on the story and TH-0004 on a document, which it decided,
// TH-0003 a second time an hour later, and TH-0005, which awaits the operator.
// TH-0001 is the fixture's own.
func ledgerProject(t *testing.T) channel.Project {
	t.Helper()
	p := withStoryInProgress(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	at := func(hour int) time.Time { return time.Date(2026, 9, 20, hour, 0, 0, 0, time.UTC) }
	must := func(_ *threads.Thread, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	decide := func(id, verdict string, hour int) {
		t.Helper()
		must(threads.Decide(repo, id, threads.DecideOptions{Answer: verdict, Verdict: verdict, Classes: []string{"scope"}, Reason: "It costs less."}, at(hour)))
	}
	agent := "agent-" + storyInProgress
	for _, x := range [][2]string{{"How wide?", storyInProgress}, {"How long?", storyInProgress}, {"Is it right?", "design/system/overview.md"}, {"Who pays?", storyInProgress}} {
		must(threads.New(repo, threads.NewOptions{Title: x[0], On: x[1], Author: agent, Text: x[0], Now: at(9)}))
	}
	decide("TH-0002", "Nine metres.", 10)
	decide("TH-0003", "Forty metres.", 10)
	decide("TH-0004", "It is right.", 10)
	must(threads.Reply(repo, "TH-0003", agent, "And now?", at(10)))
	decide("TH-0003", "Fifty metres.", 11)
	return p
}

// delegateHost is a host with the delegate host action on or off, and undecided
// for what flai serve keeps of its runs.
func delegateHost(on bool, undecided func(*workitem.Repo, bool) ([]ledger.Undecided, error)) Host {
	return Host{Enabled: func(action, _ string) bool { return on && action == ActionDelegate }, Undecided: undecided}
}

// failedRun is what flai serve kept of a run that failed on TH-0005.
func failedRun(*workitem.Repo, bool) ([]ledger.Undecided, error) {
	return []ledger.Undecided{{Thread: "TH-0005", At: "2026-09-20T12:00:00Z", Why: "the delegate's run failed: exit status 1"}}, nil
}

func noRuns(*workitem.Repo, bool) ([]ledger.Undecided, error) { return nil, nil }

func ledgerOf(t *testing.T, p channel.Project, now time.Time, host Host) *ledger.Ledger {
	t.Helper()
	res, e := MethodsFor("test", func() time.Time { return now }, host)[methodLedger](t.Context(), p, json.RawMessage(`{}`))
	if e != nil {
		t.Fatalf("ledger.get: %+v", e)
	}
	var l ledger.Ledger
	if err := json.Unmarshal(res.(Written).Data, &l); err != nil {
		t.Fatal(err)
	}
	return &l
}

// S-1140 criterion 10: ledger.get answers every line with its card, whether the
// delegate is on, off, or left a thread undecided, and when what became of its
// runs cannot be read it is served all the same and says so.
func TestLedgerGetSaysWhatTheHostKnowsOfTheDelegate(t *testing.T) {
	p := ledgerProject(t)
	broken := func(*workitem.Repo, bool) ([]ledger.Undecided, error) {
		return nil, errors.New("its file does not read")
	}
	nothingKept := func(*workitem.Repo, bool) ([]ledger.Undecided, error) { return nil, fs.ErrNotExist }
	unasked := func(*workitem.Repo, bool) ([]ledger.Undecided, error) {
		t.Error("the delegate's runs are read while it is off")
		return nil, nil
	}
	for name, c := range map[string]struct {
		host    Host
		state   ledger.State
		why     ledger.WhyKind // "" for TH-0005 still the delegate's to take
		problem string
	}{
		"on":                  {delegateHost(true, noRuns), ledger.On, "", ""},
		"off":                 {delegateHost(false, unasked), ledger.Off, ledger.WhyDelegateOff, ""},
		"a run failed":        {delegateHost(true, failedRun), ledger.On, ledger.WhyUndecided, ""},
		"no run was made yet": {delegateHost(true, nothingKept), ledger.On, "", ""},
		"the reading fails":   {delegateHost(true, broken), ledger.On, "", "its file does not read"},
		"no flai serve":       {delegateHost(true, nil), ledger.On, "", "no flai serve answers here"},
	} {
		t.Run(name, func(t *testing.T) {
			// half an hour after the thread was asked, so that it has not waited past the delegate's schedule
			l := ledgerOf(t, p, time.Date(2026, 9, 20, 9, 30, 0, 0, time.UTC), c.host)
			var why ledger.WhyKind
			for _, ln := range l.NeedsYou {
				if ln.Thread == "TH-0005" {
					why = ln.Why.Kind
				}
			}
			if l.Delegate != c.state || why != c.why || len(l.Decided) != 4 {
				t.Errorf("the delegate is %s, TH-0005 needs the operator for %q, and %d decisions are listed", l.Delegate, why, len(l.Decided))
			}
			for _, ln := range slices.Concat(l.NeedsYou, l.Decided, l.Done) {
				if ln.Card == nil {
					t.Errorf("the line of %s has no card", ln.Thread)
				}
			}
			if (len(l.Problems) > 0) != (c.problem != "") || !strings.Contains(strings.Join(l.Problems, "\n"), c.problem) {
				t.Errorf("the problems are %q, want %q", l.Problems, c.problem)
			}
		})
	}
}

// S-1140 criterion 10: what looks like a flag reaches flai as a value, never as
// a flag of its own, and what is left out or blank is not passed.
func TestOverruleAndStrikePassValuesThatLookLikeFlags(t *testing.T) {
	p := ledgerProject(t)
	for _, c := range []struct {
		method, params string
		want           []string
	}{
		{methodOverrule, `{"id":"th-2","answer":"--dry-run","decision":"` + decidedAt + `","preference":"--by=sam","applies":"--json",` + rid + `}`,
			[]string{"thread", "overrule", "th-2", "--by=olive", "--decision=" + decidedAt, "--preference=--by=sam", "--applies=--json", "--json", "--", "--dry-run"}},
		{methodOverrule, `{"id":"TH-0002","answer":"No.","decision":"` + decidedAt + `","preference":" ","applies":"",` + rid + `}`,
			[]string{"thread", "overrule", "TH-0002", "--by=olive", "--decision=" + decidedAt, "--json", "--", "No."}},
		{methodStrike, `{"id":"P-01","reason":"--no-commit",` + rid + `}`, []string{"preference", "strike", "--reason=--no-commit", "--json", "--", "P-01"}},
		{methodStrike, `{"id":"P-01","reason":" \n ",` + rid + `}`, []string{"preference", "strike", "--json", "--", "P-01"}},
	} {
		rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
		if _, e := writeMethods(rec.run, time.Now, Host{})[c.method](t.Context(), p, json.RawMessage(c.params)); e != nil || len(rec.runs) != 1 || !slices.Equal(rec.runs[0].Args, c.want) {
			t.Errorf("%s %s ran %+v, %+v; want %q", c.method, c.params, rec.runs, e, c.want)
		}
	}
}

// S-1140 criterion 10: what flai says when it refuses an overrule, or stops half
// way, reaches the caller whole, and a thread that is not there runs nothing.
func TestOverruleSaysWhyItWasRefusedOrStopped(t *testing.T) {
	p := ledgerProject(t)
	const stopped = "the overrule on TH-0002 stopped after it had written the preference P-01: disk full. Once that is put right, make the same call again: it keeps what is written and does the rest"
	call := func(id string, ran Ran) (*recorder, *channel.Error) {
		rec := &recorder{ran: ran}
		_, e := writeMethods(rec.run, time.Now, Host{})[methodOverrule](t.Context(), p, json.RawMessage(`{"id":"`+id+`","answer":"No.","decision":"`+decidedAt+`",`+rid+`}`))
		return rec, e
	}
	fatal := func(msg string) []map[string]any { return []map[string]any{{"level": "FATAL", "err": msg}} }
	if _, e := call("TH-0002", Ran{Exit: 1, Stdout: []byte(`{"stopped":{"written":["the preference P-01"]}}`), Events: fatal(stopped)}); e == nil || e.Code != channel.CodeInternal || e.Message != stopped {
		t.Errorf("an overrule that stopped: %+v", e)
	}
	if _, e := call("TH-0002", Ran{Exit: 1, Events: fatal("rule: the delegate decided again")}); e == nil || e.Code != Rule || e.Message != "the delegate decided again" {
		t.Errorf("a refusal: %+v", e)
	}
	_, e := call("TH-0002", Ran{Exit: 4, Stdout: []byte(`{"thread":"TH-0002","stopped":{},"refused":{"findings":[{"rule":"item.sequence"}]}}`), Events: fatal(stopped)})
	if e == nil || e.Code != Refused || e.Message != stopped || e.Data.(map[string]any)["findings"] == nil {
		t.Errorf("a draft story flai check refuses: %+v", e)
	}
	if rec, e := call("TH-0099", Ran{}); e == nil || e.Code != NotFound || e.Message != "TH-0099 not found" || len(rec.runs) != 0 {
		t.Errorf("a thread that is not there: %+v, ran %d", e, len(rec.runs))
	}
}

// ledgerLab is a flai built from this tree and run on ledgerProjects in git,
// with a configuration of its own, whose author is the projects' owner.
type ledgerLab struct {
	t           *testing.T
	exe, config string
}

func newLedgerLab(t *testing.T) *ledgerLab {
	t.Helper()
	if testing.Short() {
		t.Skip("builds flai and runs it on a project in git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Identity(t, "Olive Owner", "olive@example.com")
	lab := &ledgerLab{t: t, exe: filepath.Join(t.TempDir(), "flai"), config: filepath.Join(t.TempDir(), "config.json")}
	t.Setenv("FLAI_CONFIG", lab.config)
	if err := os.WriteFile(lab.config, []byte(`{"author":"olive"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"FLAI_ROLE", "FLAI_STORY", guard.StartedByEnv} {
		t.Setenv(k, "")
	}
	if out, err := exec.Command("go", "build", "-o", lab.exe, "github.com/bytepunx/system-flow/flai").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return lab
}

func (lab *ledgerLab) project() channel.Project {
	lab.t.Helper()
	p := ledgerProject(lab.t)
	gitIn(lab.t, p.Root, "init", "-q", "-b", "main")
	gitIn(lab.t, p.Root, "add", "-A")
	gitIn(lab.t, p.Root, "commit", "-q", "-m", "harbour")
	return p
}

// says runs flai in p's folder as the operator does in a shell, and answers the
// object it prints.
func (lab *ledgerLab) says(p channel.Project, args ...string) map[string]any {
	lab.t.Helper()
	cmd := exec.Command(lab.exe, args...)
	cmd.Dir, cmd.Env = p.Root, append(os.Environ(), "FLAI_AGENT=")
	var said strings.Builder
	cmd.Stderr = &said
	out, err := cmd.Output()
	var got map[string]any
	if err != nil || json.Unmarshal(out, &got) != nil {
		lab.t.Fatalf("flai %q: %v, %s, and it printed %q", args, err, said.String(), out)
	}
	return got
}

// writes are the write methods, run by the lab's flai.
func (lab *ledgerLab) writes() map[string]channel.Method {
	return writeMethods(func(ctx context.Context, r Run) (Ran, error) { return runFlai(ctx, lab.exe, r) }, time.Now, Host{})
}

// moment is a time or a day a file holds.
var moment = regexp.MustCompile(`\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}:\d{2}Z)?`)

// commitOf is a commit an answer names.
var commitOf = regexp.MustCompile(`"commit":"[0-9a-f]+"`)

// answered is an answer as JSON, with the times and commits two runs differ in
// left out.
func (lab *ledgerLab) answered(v map[string]any) string {
	lab.t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		lab.t.Fatal(err)
	}
	return commitOf.ReplaceAllString(moment.ReplaceAllString(string(data), "<time>"), `"commit":"<commit>"`)
}

// written is every file of p but git's and flai's cache, with each time that is
// not the fixture's as <now>.
func (lab *ledgerLab) written(p channel.Project) map[string]string {
	lab.t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(p.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == ".flai-cache" {
				return filepath.SkipDir
			}
			return nil
		}
		data, err := os.ReadFile(path)
		rel, _ := filepath.Rel(p.Root, path)
		files[rel] = moment.ReplaceAllStringFunc(string(data), func(at string) string {
			if strings.HasPrefix(at, "2026-09-") {
				return at
			}
			return "<now>"
		})
		return err
	})
	if err != nil {
		lab.t.Fatal(err)
	}
	return files
}

// S-1140 criterion 10, with a real flai built from this tree: ledger.get answers
// what flai ledger --json prints, with the delegate on, off, and after a run of
// its own that failed.
func TestLedgerGetEqualsTheCommandsJSON(t *testing.T) {
	lab := newLedgerLab(t)
	p := lab.project()
	queue := filepath.Join(filepath.Dir(lab.config), "serve", "delegate-threads.json")
	if err := os.MkdirAll(filepath.Dir(queue), 0o755); err != nil {
		t.Fatal(err)
	}
	put := func(path string, v any) {
		t.Helper()
		data, err := json.Marshal(v)
		if err == nil {
			err = os.WriteFile(path, data, 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	type m = map[string]any
	for name, c := range map[string]struct {
		on   bool
		runs m
		host Host
		why  string // why TH-0005, alone, needs the operator
	}{
		"on":           {true, m{}, delegateHost(true, noRuns), "has not within the 1h its schedule leaves"},
		"off":          {false, m{}, delegateHost(false, noRuns), "the delegate is off"},
		"a run failed": {true, m{"TH-0005": m{"entry": "1 2026-09-20T09:00:00Z", "state": "given-back", "ended": "2026-09-20T12:00:00Z", "why": "the delegate's run failed: exit status 1"}}, delegateHost(true, failedRun), "the delegate's run failed: exit status 1"},
	} {
		actions := m{}
		if c.on {
			actions["delegate"] = []string{p.Root}
		}
		put(lab.config, m{"host_actions": actions})
		put(queue, m{p.Root: m{"threads": c.runs}})
		want := lab.says(p, "ledger", "--json")
		res, e := MethodsFor("test", time.Now, c.host)[methodLedger](t.Context(), p, json.RawMessage(`{}`))
		if e != nil {
			t.Fatalf("%s: %+v", name, e)
		}
		var got map[string]any
		if err := json.Unmarshal(res.(Written).Data, &got); err != nil {
			t.Fatal(err)
		}
		delete(want, "at")
		delete(got, "at")
		if !reflect.DeepEqual(want, got) {
			t.Errorf("%s: flai ledger --json prints\n%v\nand ledger.get answers\n%v", name, want, got)
		}
		needs, _ := got["needs_you"].([]any)
		if len(needs) != 1 || !strings.Contains(needs[0].(m)["why"].(m)["words"].(string), c.why) {
			t.Errorf("%s: what needs the operator is %v, want TH-0005 since %q", name, needs, c.why)
		}
	}
}

// S-1140 criterion 10, with a real flai built from this tree: an overrule and a
// strike through the API write the files the commands write, in the owner's
// name, and a refused one writes nothing and says why in flai's words.
func TestOverruleAndStrikeWriteWhatTheCommandsWrite(t *testing.T) {
	lab := newLedgerLab(t)
	here, there := lab.project(), lab.project()
	methods := lab.writes()
	asked := 0
	call := func(method string, params map[string]any) (map[string]any, *channel.Error) {
		t.Helper()
		asked++
		params["request_id"] = "req-0000000" + string(rune('a'+asked))
		raw, err := json.Marshal(params)
		if err != nil {
			t.Fatal(err)
		}
		res, e := methods[method](t.Context(), here, raw)
		if e != nil {
			return nil, e
		}
		var got map[string]any
		if err := json.Unmarshal(res.(Written).Data, &got); err != nil {
			t.Fatal(err)
		}
		return got, nil
	}
	type m = map[string]any
	for _, c := range []struct {
		method string
		params m
		args   []string
		wrote  string // what some file holds then
	}{
		{methodOverrule, m{"id": "TH-0002", "answer": "--json\n\nTen metres.", "decision": decidedAt, "preference": "Build it wide", "applies": "Both would do"},
			[]string{"thread", "overrule", "TH-0002", "--json", "--decision", decidedAt, "--preference", "Build it wide", "--applies", "Both would do", "--", "--json\n\nTen metres."}, "<now> olive (overrule)"},
		{methodOverrule, m{"id": "th-4", "answer": "It is wrong.", "decision": decidedAt},
			[]string{"thread", "overrule", "th-4", "--json", "--decision", decidedAt, "It is wrong."}, "draft: true"},
		{methodStrike, m{"id": "P-1", "reason": "It was for one berth"},
			[]string{"preference", "strike", "P-1", "--json", "--reason", "It was for one berth"}, "It was for one berth"},
	} {
		got, e := call(c.method, c.params)
		if e != nil {
			t.Fatalf("%s %v: %+v", c.method, c.params, e)
		}
		if is, want := lab.answered(got), lab.answered(lab.says(there, c.args...)); is != want {
			t.Errorf("%s answers\n%s\nand the command\n%s", c.method, is, want)
		}
		a, b := lab.written(here), lab.written(there)
		for path := range b {
			if a[path] != b[path] {
				t.Errorf("%s: %s is\n%s\nand by the command\n%s", c.method, path, a[path], b[path])
			}
		}
		if len(a) != len(b) {
			t.Errorf("%s wrote %d files, and the command %d", c.method, len(a), len(b))
		}
		if !strings.Contains(strings.Join(slices.Collect(maps.Values(a)), "\n"), c.wrote) {
			t.Errorf("%s: no file holds %q", c.method, c.wrote)
		}
	}
	struck := lab.says(here, "preference", "list", "--all", "--json")["struck"].([]any)
	if len(struck) != 1 || struck[0].(map[string]any)["struck_by"] != "olive" {
		t.Errorf("the preference struck is %v, want it struck by the owner", struck)
	}
	was, head := lab.written(here), gitIn(t, here.Root, "rev-parse", "HEAD")
	for name, c := range map[string]struct {
		method string
		params m
		code   int
		said   string
	}{
		"no answer":                 {methodOverrule, m{"id": "TH-0003", "decision": decidedAt}, channel.CodeInvalidParams, "answer is required"},
		"no time":                   {methodOverrule, m{"id": "TH-0003", "answer": "No."}, channel.CodeInvalidParams, "decision is required"},
		"a thread that is none":     {methodOverrule, m{"id": "TH-0099", "answer": "No.", "decision": decidedAt}, NotFound, "TH-0099 not found"},
		"no decision":               {methodOverrule, m{"id": "TH-0005", "answer": "No.", "decision": decidedAt}, Rule, "TH-0005 has no decision of the delegate's to overrule"},
		"a newer decision":          {methodOverrule, m{"id": "TH-0003", "answer": "No.", "decision": decidedAt}, Rule, "is no longer the newest on TH-0003"},
		"a preference not taken":    {methodOverrule, m{"id": "TH-0003", "answer": "No.", "decision": "2026-09-20T11:00:00Z", "preference": "Dredge it. Then build"}, Rule, "the preference given with the overrule on TH-0003"},
		"a preference that is none": {methodStrike, m{"id": "P-99"}, Rule, "the operator's preferences have no P-99"},
		"one struck already":        {methodStrike, m{"id": "P-01"}, Rule, "P-01 was struck already"},
	} {
		if _, e := call(c.method, c.params); e == nil || e.Code != c.code || !strings.Contains(e.Message, c.said) || strings.HasPrefix(e.Message, "rule:") {
			t.Errorf("%s: %+v, want code %d saying %q", name, e, c.code, c.said)
		}
	}
	if !maps.Equal(was, lab.written(here)) || gitIn(t, here.Root, "rev-parse", "HEAD") != head {
		t.Error("a refused call wrote something")
	}
}

// S-1140 criterion 10, with a real flai built from this tree: an overrule that
// stops half way says what it wrote, a repeat of the request is told the same
// and runs nothing, and the same call under a new request ID does the rest.
func TestAnOverruleThatStoppedIsFinishedByANewRequest(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes to any folder")
	}
	lab := newLedgerLab(t)
	p := lab.project()
	dir := filepath.Join(p.Root, "wip", "threads")
	overrule := lab.writes()[methodOverrule]
	call := func(request string) *channel.Error {
		_, e := overrule(t.Context(), p, json.RawMessage(`{"id":"TH-0002","answer":"Ten metres.","decision":"`+decidedAt+`","preference":"Build it wide","request_id":"`+request+`"}`))
		return e
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	first := call("req-00000001")
	if first == nil || first.Code != channel.CodeInternal || !strings.Contains(first.Message, "stopped after it had written the preference P-01") || !strings.Contains(first.Message, "make the same call again") {
		t.Fatalf("the overrule that stopped: %+v", first)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if again := call("req-00000001"); again == nil || again.Message != first.Message {
		t.Errorf("the request repeated: %+v", again)
	}
	if e := call("req-00000002"); e != nil {
		t.Fatalf("the same call under a new request ID: %+v", e)
	}
	all := strings.Join(slices.Collect(maps.Values(lab.written(p))), "\n")
	if strings.Count(all, "### P-01") != 1 || strings.Contains(all, "### P-02") || strings.Count(all, "olive (overrule)") != 1 {
		t.Error("the second call did not finish the overrule once")
	}
}
