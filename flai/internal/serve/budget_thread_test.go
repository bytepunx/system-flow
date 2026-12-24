//go:build !windows

package serve

import (
	"maps"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// loginKey is the account the tests' failed login is on.
const loginKey = "claude-code meclod"

// newLoginLab is a readyEmptyLab whose clock moves only when the test moves
// it, so that a budget state's backoff passes when the test says.
func newLoginLab(t *testing.T) *readyEmptyLab {
	t.Helper()
	lab := newReadyEmptyLab(t, 2)
	lab.clock = time.Now().UTC().Truncate(time.Second)
	lab.o.Now = func() time.Time { return lab.clock }
	lab.restart()
	return lab
}

// alongside is a second project served by the same flai serve as lab, its
// launcher on lab's serve folder.
func (lab *readyEmptyLab) alongside() *readyEmptyLab {
	lab.t.Helper()
	other := newLoginLab(lab.t)
	other.clock = lab.clock
	other.o.Dir = lab.o.Dir
	other.o.Now = func() time.Time { return lab.clock }
	other.restart()
	return other
}

// failLogin records the end of the orchestrator's run in lab's project,
// started at the lab's clock, on the harness's failed login under loginKey.
func (lab *readyEmptyLab) failLogin() budgetChange {
	lab.t.Helper()
	run := BudgetProbe{Root: lab.root, Work: "orchestrator", Session: "s-orchestrator", Started: lab.clock.Format(time.RFC3339)}
	ch, err := lab.o.Dir.budgetEnded(loginKey, run, loginFailed(), lab.clock)
	if err != nil {
		lab.t.Fatal(err)
	}
	return ch
}

// manifestThreads are the threads on lab's system-flow.yaml, open or
// resolved.
func (lab *readyEmptyLab) manifestThreads() []*threads.Thread {
	lab.t.Helper()
	all, err := threads.For(lab.repo, "system-flow.yaml")
	if err != nil {
		lab.t.Fatal(err)
	}
	return all
}

// loginThread is the one thread on lab's system-flow.yaml, open, on
// loginKey's failed login, by flai serve, with one entry, no warning logged.
func (lab *readyEmptyLab) loginThread(when string) *threads.Thread {
	lab.t.Helper()
	if strings.Contains(lab.logs.String(), "level=WARN") {
		lab.t.Fatalf("%s: warned:\n%s", when, lab.logs.String())
	}
	ths := lab.manifestThreads()
	if len(ths) != 1 {
		lab.t.Fatalf("%s: %d threads on system-flow.yaml, want 1: %+v", when, len(ths), ths)
	}
	th := ths[0]
	if !th.Open() || th.Title != loginThreadTitle(loginKey) || th.Opener() != "flai serve" || len(th.Entries()) != 1 {
		lab.t.Fatalf("%s: the thread is %q by %q, open %v, with %d entries", when, th.Title, th.Opener(), th.Open(), len(th.Entries()))
	}
	return th
}

// recorded is what budget-threads.json in lab's serve folder records.
func (lab *readyEmptyLab) recorded() budgetThreads {
	lab.t.Helper()
	all, err := lab.o.Dir.loginThreads()
	if err != nil {
		lab.t.Fatal(err)
	}
	return all
}

// I-0412, ADR-0332 §4: a failed-login state opens one thread to the operator
// on system-flow.yaml in each project flai serve serves, at its look, naming
// the key, when the state was set and by which run, how to renew the login,
// and that Clear the hold lifts the hold, the entry carrying it as its action
// (S-1039) and its words naming no command for it; each is recorded by
// project and key. Later looks, the state's extension, and a restart of flai serve
// open no second thread.
func TestAFailedLoginOpensOneThreadInEachProjectOnce(t *testing.T) {
	lab := newLoginLab(t)
	other := lab.alongside()
	at := lab.clock.Format(time.RFC3339)
	lab.failLogin()
	lab.looks(1)
	other.looks(1)

	mine, theirs := lab.loginThread("the first look"), other.loginThread("the other project's first look")
	for _, c := range []struct {
		th    *threads.Thread
		where string
	}{{mine, "in this project"}, {theirs, "in " + lab.root}} {
		text := c.th.Entries()[0].Text
		for _, want := range []string{
			"flai serve holds every start on `claude-code meclod`, in every project this host serves:",
			"ended on the harness's failed login (authentication_failed), and the hold was set at " + at,
			" by orchestrator's run started at " + at + " " + c.where + ".",
			"Renew the harness's login on the host, such as with `claude /login` for Claude Code.",
			"the next probe after the login is renewed ends clean, clears the hold, and resolves this thread.",
			"To lift the hold now, **Clear the hold**.",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: the thread's text lacks %q:\n%s", c.th.ID, want, text)
			}
		}
		if strings.Contains(text, "flai serve budget clear") {
			t.Errorf("%s: the thread's text names the command:\n%s", c.th.ID, text)
		}
		acts := c.th.Entries()[0].Actions
		if len(acts) != 1 {
			t.Fatalf("%s: the entry's actions = %+v, want Clear the hold alone", c.th.ID, acts)
		}
		if a := acts[0]; a.Method != "budget.clear" || a.Label != "Clear the hold" || a.Params["provider"] != loginKey || len(a.Params) != 1 || a.Follow.Kind != actions.FollowAnswer {
			t.Errorf("%s: the entry's action = %+v, want budget.clear on %q labelled Clear the hold, followed by its answer", c.th.ID, a, loginKey)
		}
	}
	want := budgetThreads{lab.root: {loginKey: mine.ID}, other.root: {loginKey: theirs.ID}}
	if got := lab.recorded(); !maps.EqualFunc(got, want, maps.Equal) {
		t.Errorf("recorded %v, want %v", got, want)
	}

	lab.looks(2)
	other.looks(2)
	lab.clock = lab.clock.Add(budgetBackoffFirst)
	if ch := lab.failLogin(); ch.Kind != budgetExtended {
		t.Fatalf("the second end: %+v, want an extension", ch)
	}
	lab.looks(1)
	other.looks(1)
	lab.restart()
	other.restart()
	lab.looks(2)
	other.looks(2)
	if th := lab.loginThread("looks, an extension, and a restart"); th.ID != mine.ID {
		t.Errorf("the thread is %s, want %s", th.ID, mine.ID)
	}
	if th := other.loginThread("the other project's looks, the extension, and a restart"); th.ID != theirs.ID {
		t.Errorf("the other project's thread is %s, want %s", th.ID, theirs.ID)
	}
}

// ADR-0332 §4: a usage limit opens no thread and records none: it resets on
// its own.
func TestAUsageLimitOpensNoLoginThread(t *testing.T) {
	lab := newLoginLab(t)
	run := BudgetProbe{Root: lab.root, Work: "orchestrator", Started: lab.clock.Format(time.RFC3339)}
	if _, err := lab.o.Dir.budgetEnded(loginKey, run, limited(time.Time{}), lab.clock); err != nil {
		t.Fatal(err)
	}
	lab.looks(2)
	if ths := lab.manifestThreads(); len(ths) != 0 {
		t.Errorf("threads on system-flow.yaml: %+v, want none", ths)
	}
	if _, err := os.Stat(lab.o.Dir.budgetThreadsFile()); !os.IsNotExist(err) {
		t.Errorf("budget-threads.json: %v, want none written", err)
	}
}

// resolvedLogin checks that th, lab's thread on the failed login, is
// resolved by flai serve with an entry that says want, and that the record
// of lab's project is forgotten; and that a later look writes nothing more.
func (lab *readyEmptyLab) resolvedLogin(th *threads.Thread, want string) {
	lab.t.Helper()
	got, err := threads.Get(lab.repo, th.ID)
	if err != nil {
		lab.t.Fatal(err)
	}
	entries := got.Entries()
	if got.Open() || len(entries) != 2 || entries[1].Author != "flai serve" || entries[1].Text != "Resolved: "+want {
		lab.t.Fatalf("the thread once the state cleared, open %v:\n%s\nwant resolved with %q", got.Open(), got.Body, want)
	}
	if rec, ok := lab.recorded()[lab.root]; ok {
		lab.t.Errorf("the project's record once its thread was resolved: %v, want none", rec)
	}
	lab.looks(1)
	if ths := lab.manifestThreads(); len(ths) != 1 || len(ths[0].Entries()) != 2 {
		lab.t.Errorf("a later look: %+v, want the one resolved thread, unchanged", ths)
	}
	if strings.Contains(lab.logs.String(), "level=WARN") {
		lab.t.Errorf("warned:\n%s", lab.logs.String())
	}
}

// ADR-0332 §4: a failed-login state cleared by hand, in another process,
// resolves the thread at the next look, saying the login hold cleared
// outside flai serve, and forgets it.
func TestALoginHoldClearedByHandResolvesItsThread(t *testing.T) {
	lab := newLoginLab(t)
	lab.failLogin()
	lab.looks(1)
	th := lab.loginThread("the first look")
	if _, err := lab.o.Dir.ClearBudgets([]string{loginKey}); err != nil {
		t.Fatal(err)
	}
	lab.clock = lab.clock.Add(time.Minute) // the next look, an entry of its own
	lab.looks(1)
	lab.resolvedLogin(th, "The login hold on `claude-code meclod` cleared outside this flai serve: by hand, from the dashboard's **Clear the hold** or on the host, "+
		"or by a change of the harness's program, arguments, or login. Starts on it go again.")
}

// ADR-0332 §4: a failed-login state that flai serve's probe clears resolves
// the thread in each project, saying how it cleared.
func TestALoginHoldTheProbeClearsResolvesItsThreadInEachProject(t *testing.T) {
	lab := newLoginLab(t)
	other := lab.alongside()
	lab.failLogin()
	lab.looks(1)
	other.looks(1)
	mine, theirs := lab.loginThread("the first look"), other.loginThread("the other project's first look")
	lab.clock = lab.clock.Add(budgetBackoffFirst)
	probe := &AgentRun{Agent: "orchestrator", BudgetKey: loginKey, Session: "probe", Started: lab.clock.Format(time.RFC3339)}
	if gate := lab.l.budgetStart(probe); !gate.Probe {
		t.Fatalf("the start once the backoff passed: %+v, want the probe", gate)
	}
	lab.l.budgetEnded(probe, nil)
	lab.logs.Reset() // the clear's notice warns that the host has no channel
	lab.looks(1)
	other.looks(1)
	why := "The login hold on `claude-code meclod` cleared: the probe ended on no failed login. Starts on it go again."
	lab.resolvedLogin(mine, why)
	other.resolvedLogin(theirs, why)
	if all := lab.recorded(); len(all) != 0 {
		t.Errorf("recorded %v once both threads were resolved, want none", all)
	}
}

// ADR-0332 §4: a thread on a failed login that cannot be written is warned
// of, records nothing, and leaves the look to go on; the next look that can
// write opens the one thread.
func TestALoginThreadThatCannotBeWrittenIsWarnedOf(t *testing.T) {
	lab := newLoginLab(t)
	dir := threads.Dir(lab.repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	lab.failLogin()
	lab.looks(1)
	if logged := lab.logs.String(); !strings.Contains(logged, `level=WARN msg="login thread: the thread on a failed login could not be opened`) {
		t.Errorf("not warned:\n%s", logged)
	}
	if ths := lab.manifestThreads(); len(ths) != 0 {
		t.Errorf("threads: %+v, want none", ths)
	}
	if all := lab.recorded(); len(all) != 0 {
		t.Errorf("recorded %v, want none", all)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	lab.logs.Reset()
	lab.looks(2)
	th := lab.loginThread("the looks once the thread can be written")
	if got := lab.recorded()[lab.root][loginKey]; got != th.ID {
		t.Errorf("recorded %q, want %s", got, th.ID)
	}
}

// ADR-0332 §4: a thread opened whose record cannot be kept is warned of, and
// the next look finds it by its title rather than open a second.
func TestALoginThreadWhoseRecordCannotBeKeptIsFoundByItsTitle(t *testing.T) {
	lab := newLoginLab(t)
	lab.failLogin()
	serve := string(lab.o.Dir)
	if err := os.Chmod(serve, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(serve, 0o700) })
	lab.looks(2)
	if logged := lab.logs.String(); !strings.Contains(logged, `level=WARN msg="login thread: the record of the threads on a failed login could not be kept`) {
		t.Errorf("not warned:\n%s", logged)
	}
	if err := os.Chmod(serve, 0o700); err != nil {
		t.Fatal(err)
	}
	lab.logs.Reset()
	lab.looks(1)
	th := lab.loginThread("a look once the record can be kept")
	if got := lab.recorded()[lab.root][loginKey]; got != th.ID {
		t.Errorf("recorded %q, want %s", got, th.ID)
	}
}

// ADR-0332 §4: a record that does not parse is warned of; the look resolves
// the open thread of a key that no longer holds, found by its title, and
// keeps the record afresh.
func TestALostLoginRecordResolvesTheThreadsByTheirTitles(t *testing.T) {
	lab := newLoginLab(t)
	lab.failLogin()
	lab.looks(1)
	th := lab.loginThread("the first look")
	if _, err := lab.o.Dir.ClearBudgets(nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lab.o.Dir.budgetThreadsFile(), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	lab.clock = lab.clock.Add(time.Minute)
	lab.looks(1)
	if logged := lab.logs.String(); !strings.Contains(logged, `level=WARN msg="login thread: the record of the threads on a failed login could not be read`) {
		t.Errorf("not warned:\n%s", logged)
	}
	lab.logs.Reset()
	lab.resolvedLogin(th, "The login hold on `claude-code meclod` cleared outside this flai serve: by hand, from the dashboard's **Clear the hold** or on the host, "+
		"or by a change of the harness's program, arguments, or login. Starts on it go again.")
}
