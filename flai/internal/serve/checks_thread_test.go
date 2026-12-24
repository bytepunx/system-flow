//go:build !windows

package serve

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// hostWideRefusal is a refusal as config.ChecksConfig.HostWideRefusal words it.
const hostWideRefusal = "this host's configuration still holds a host-wide checks list (checks.commands: authstar), which reaches no project since ADR-0341: " +
	"every checks run on this host is refused until the operator moves it to the projects it was written for with " +
	"flai serve checks move --to <root> [--to <root> ...], or removes it with flai serve checks clear --host-wide"

// hostWideLab is a readyEmptyLab whose checks setting is cfg, read at every
// look as the host configuration is, whose journal is kept in journal, and
// whose clock moves only when the test moves it.
type hostWideLab struct {
	*readyEmptyLab
	cfg     ChecksConfig
	err     error
	journal []hostapi.Entry
}

func newHostWideLab(t *testing.T, cfg ChecksConfig) *hostWideLab {
	t.Helper()
	lab := &hostWideLab{readyEmptyLab: newReadyEmptyLab(t, 2), cfg: cfg}
	lab.clock = time.Now().UTC().Truncate(time.Second)
	lab.o.Now = func() time.Time { return lab.clock }
	lab.o.Host.Record = func(e hostapi.Entry) { lab.journal = append(lab.journal, e) }
	lab.o.Checks = func(*workitem.Repo) (ChecksConfig, error) { return lab.cfg, lab.err }
	lab.restart()
	return lab
}

// heldWarnings counts the warnings that the host-wide list is held.
func (lab *hostWideLab) heldWarnings() int {
	return strings.Count(lab.logs.String(), `level=WARN msg="host-wide checks list held`)
}

// checksRecord is what checks-threads.json records.
func (lab *hostWideLab) checksRecord() checksThreads {
	lab.t.Helper()
	all, err := lab.o.Dir.checksThreads()
	if err != nil {
		lab.t.Fatal(err)
	}
	return all
}

// checksThread is the one thread on lab's system-flow.yaml, by flai serve,
// titled for the held list.
func (lab *hostWideLab) checksThread(when string) *threads.Thread {
	lab.t.Helper()
	ths := lab.manifestThreads()
	if len(ths) != 1 {
		lab.t.Fatalf("%s: %d threads on system-flow.yaml, want 1: %+v", when, len(ths), ths)
	}
	th := ths[0]
	if th.Title != checksThreadTitle || th.Opener() != "flai serve" {
		lab.t.Fatalf("%s: the thread is %q by %q", when, th.Title, th.Opener())
	}
	return th
}

// I-0450, ADR-0341 §4: while the host holds a host-wide checks list, the look
// of a project with the checks action on opens one thread to the operator on
// system-flow.yaml, records it, and journals and warns once; later looks and
// a restart open nothing more and journal nothing more. S-1040: the thread
// carries Move the checks, into this project's main checkout, and Clear the
// checks, says what each does, and names no command.
func TestAHeldHostWideChecksListOpensOneThreadAndJournalsOnce(t *testing.T) {
	lab := newHostWideLab(t, ChecksConfig{Enabled: true, Refused: hostWideRefusal})
	lab.looks(1)

	th := lab.checksThread("the first look")
	if !th.Open() || len(th.Entries()) != 1 {
		t.Fatalf("the thread: open %v with %d entries, want open with one", th.Open(), len(th.Entries()))
	}
	opening := th.Entries()[0]
	text := opening.Text
	for _, want := range []string{
		"This host's configuration holds a host-wide checks list, which reaches no project since ADR-0341: every checks run on this host, in this project too, is refused",
		"**Move the checks** makes the list this project's own checks, in its main checkout `" + lab.root + "`, and removes it from the host.",
		"It moves the list into this project alone.",
		"**Clear the checks** removes the list for good",
		"flai serve resolves this thread.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the thread's text lacks %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"flai serve checks", hostWideRefusal} {
		if strings.Contains(text, unwanted) {
			t.Errorf("the thread's text still names %q:\n%s", unwanted, text)
		}
	}
	klusterActSame(t, "the checks thread", opening.Actions, []actions.Action{actions.ChecksMove(lab.root), actions.ChecksClear()})
	if move := tierActOn(t, opening, "settings.checks_move"); move.Label != "Move the checks" || !reflect.DeepEqual(move.Params["to"], []any{lab.root}) {
		t.Errorf("the move: %+v, want Move the checks into %s alone", move, lab.root)
	}
	if clearAct := tierActOn(t, opening, "settings.checks_clear"); clearAct.Label != "Clear the checks" || clearAct.Confirm == "" {
		t.Errorf("the clear: %+v, want Clear the checks, asked first", clearAct)
	}
	if got := lab.checksRecord(); len(got) != 1 || got[lab.root] != th.ID {
		t.Errorf("recorded %v, want %s for %s", got, th.ID, lab.root)
	}
	if len(lab.journal) != 1 {
		t.Fatalf("journalled %+v, want one entry", lab.journal)
	}
	e := lab.journal[0]
	if e.Action != hostapi.ActionChecks || e.Method != "serve.look" || e.By != "flai serve" || e.Outcome != "refused" || e.Detail != hostWideRefusal ||
		e.Project != "t" || e.Root != lab.root || e.At != lab.clock.Format(time.RFC3339) {
		t.Errorf("the journal's entry: %+v", e)
	}
	if n := lab.heldWarnings(); n != 1 {
		t.Errorf("warned %d times that the list is held, want once:\n%s", n, lab.logs.String())
	}

	lab.looks(2)
	lab.restart()
	lab.looks(2)
	if again := lab.checksThread("later looks and a restart"); again.ID != th.ID || !again.Open() || len(again.Entries()) != 1 {
		t.Errorf("the thread is %s, open %v, with %d entries; want %s unchanged", again.ID, again.Open(), len(again.Entries()), th.ID)
	}
	if len(lab.journal) != 1 || lab.heldWarnings() != 1 {
		t.Errorf("journalled %d entries and warned %d times, want one each", len(lab.journal), lab.heldWarnings())
	}
}

// ADR-0341 §4: a project with the checks action off is told nothing: no
// thread, no record, no journal.
func TestNoChecksThreadWhileTheChecksActionIsOff(t *testing.T) {
	lab := newHostWideLab(t, ChecksConfig{Refused: hostWideRefusal})
	lab.looks(2)
	if ths := lab.manifestThreads(); len(ths) != 0 {
		t.Errorf("threads on system-flow.yaml: %+v, want none", ths)
	}
	if _, err := os.Stat(lab.o.Dir.checksThreadsFile()); !os.IsNotExist(err) {
		t.Errorf("checks-threads.json: %v, want none written", err)
	}
	if len(lab.journal) != 0 || lab.heldWarnings() != 0 {
		t.Errorf("journalled %+v and warned %d times, want neither", lab.journal, lab.heldWarnings())
	}
}

// resolvedChecks checks that th is resolved by flai serve with an entry that
// says want, that the project's record is forgotten, and that a later look
// writes nothing more.
func (lab *hostWideLab) resolvedChecks(th *threads.Thread, want string) {
	lab.t.Helper()
	got, err := threads.Get(lab.repo, th.ID)
	if err != nil {
		lab.t.Fatal(err)
	}
	entries := got.Entries()
	if got.Open() || len(entries) != 2 || entries[1].Author != "flai serve" || entries[1].Text != "Resolved: "+want {
		lab.t.Fatalf("the thread, open %v:\n%s\nwant resolved with %q", got.Open(), got.Body, want)
	}
	if id, ok := lab.checksRecord()[lab.root]; ok {
		lab.t.Errorf("the project's record once its thread was resolved: %s, want none", id)
	}
	lab.looks(1)
	if ths := lab.manifestThreads(); len(ths) != 1 || len(ths[0].Entries()) != 2 {
		lab.t.Errorf("a later look: %+v, want the one resolved thread, unchanged", ths)
	}
	if len(lab.journal) != 1 {
		lab.t.Errorf("journalled %+v, want only the opening's entry", lab.journal)
	}
}

// ADR-0341 §4: once the host-wide keys are gone, the next look resolves the
// thread, saying each project runs its own checks, and forgets it.
func TestAChecksThreadIsResolvedOnceTheKeysAreGone(t *testing.T) {
	lab := newHostWideLab(t, ChecksConfig{Enabled: true, Refused: hostWideRefusal})
	lab.looks(1)
	th := lab.checksThread("the first look")
	lab.cfg.Refused = ""
	lab.clock = lab.clock.Add(time.Minute) // the next look, an entry of its own
	lab.looks(1)
	lab.resolvedChecks(th, "The host-wide checks list is gone from this host's configuration: each project runs its own checks, its override, else its manifest's `checks:`.")
}

// ADR-0341 §4: the thread goes to a project with the checks action on, so
// turning the action off resolves it, saying so.
func TestAChecksThreadIsResolvedWhenTheChecksActionIsTurnedOff(t *testing.T) {
	lab := newHostWideLab(t, ChecksConfig{Enabled: true, Refused: hostWideRefusal})
	lab.looks(1)
	th := lab.checksThread("the first look")
	lab.cfg.Enabled = false
	lab.clock = lab.clock.Add(time.Minute)
	lab.looks(1)
	lab.resolvedChecks(th, "The checks action is off for this project, so no checks run here to be refused; "+
		"flai serve opens this thread again if it is turned on while the host still holds the host-wide list.")
}

// ADR-0341 §4: a thread the operator resolved by hand while the list is still
// held is not opened again while it is recorded.
func TestAChecksThreadResolvedByHandIsNotOpenedAgain(t *testing.T) {
	lab := newHostWideLab(t, ChecksConfig{Enabled: true, Refused: hostWideRefusal})
	lab.looks(1)
	th := lab.checksThread("the first look")
	lab.clock = lab.clock.Add(time.Minute)
	if _, err := threads.Resolve(lab.repo, th.ID, "alex", "seen", lab.clock); err != nil {
		t.Fatal(err)
	}
	lab.looks(2)
	if got := lab.checksThread("looks after the operator resolved it"); got.ID != th.ID || got.Open() {
		t.Errorf("the thread is %s, open %v; want %s, resolved", got.ID, got.Open(), th.ID)
	}
	if len(lab.journal) != 1 || lab.heldWarnings() != 1 {
		t.Errorf("journalled %d entries and warned %d times, want one each", len(lab.journal), lab.heldWarnings())
	}
}

// ADR-0341 §4: a look with nothing held and nothing recorded reads no thread
// and writes no record: an open thread of the title that is not recorded is
// left as it is.
func TestNothingHeldReadsAndWritesNoChecksThread(t *testing.T) {
	lab := newHostWideLab(t, ChecksConfig{Enabled: true})
	stray, err := threads.New(lab.repo, threads.NewOptions{Title: checksThreadTitle, On: manifest.File, Author: readyEmptyAuthor, Text: "stray", Now: lab.clock})
	if err != nil {
		t.Fatal(err)
	}
	lab.looks(2)
	if th := lab.checksThread("looks with nothing held"); th.ID != stray.ID || !th.Open() || len(th.Entries()) != 1 {
		t.Errorf("the stray thread is %s, open %v, with %d entries; want it untouched", th.ID, th.Open(), len(th.Entries()))
	}
	if _, err := os.Stat(lab.o.Dir.checksThreadsFile()); !os.IsNotExist(err) {
		t.Errorf("checks-threads.json: %v, want none written", err)
	}
	if len(lab.journal) != 0 || strings.Contains(lab.logs.String(), "checks") {
		t.Errorf("journalled %+v; logged:\n%s\nwant nothing on checks", lab.journal, lab.logs.String())
	}
}

// ADR-0341 §4: an open thread flai serve opened on the held list but did not
// record is adopted by its title rather than opened again, journalling
// nothing.
func TestAnUnrecordedChecksThreadIsAdoptedByItsTitle(t *testing.T) {
	lab := newHostWideLab(t, ChecksConfig{Enabled: true, Refused: hostWideRefusal})
	open, err := threads.New(lab.repo, threads.NewOptions{Title: checksThreadTitle, On: manifest.File, Author: readyEmptyAuthor, Text: "opened before", Now: lab.clock})
	if err != nil {
		t.Fatal(err)
	}
	lab.looks(2)
	if th := lab.checksThread("looks with an unrecorded thread"); th.ID != open.ID {
		t.Errorf("the thread is %s, want %s", th.ID, open.ID)
	}
	if got := lab.checksRecord()[lab.root]; got != open.ID {
		t.Errorf("recorded %q, want %s", got, open.ID)
	}
	if len(lab.journal) != 0 || lab.heldWarnings() != 0 {
		t.Errorf("journalled %+v and warned %d times, want neither", lab.journal, lab.heldWarnings())
	}
}

// ADR-0341 §4: a record that does not parse is warned of; with the list gone,
// the look resolves the open thread found by its title and keeps the record
// afresh.
func TestALostChecksRecordResolvesTheThreadByItsTitle(t *testing.T) {
	lab := newHostWideLab(t, ChecksConfig{Enabled: true, Refused: hostWideRefusal})
	lab.looks(1)
	th := lab.checksThread("the first look")
	if err := os.WriteFile(lab.o.Dir.checksThreadsFile(), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Refused = ""
	lab.clock = lab.clock.Add(time.Minute)
	lab.looks(1)
	if logged := lab.logs.String(); !strings.Contains(logged, `level=WARN msg="checks thread: the record of the threads on a host-wide checks list could not be read`) {
		t.Errorf("not warned:\n%s", logged)
	}
	lab.resolvedChecks(th, "The host-wide checks list is gone from this host's configuration: each project runs its own checks, its override, else its manifest's `checks:`.")
}

// ADR-0341 §4: a host configuration that cannot be read is warned of, and the
// look goes on, leaving the thread as it is.
func TestAnUnreadableChecksSettingLeavesTheChecksThread(t *testing.T) {
	lab := newHostWideLab(t, ChecksConfig{Enabled: true, Refused: hostWideRefusal})
	lab.looks(1)
	th := lab.checksThread("the first look")
	lab.err = errors.New("config.json: unexpected end of JSON input")
	lab.looks(1)
	if logged := lab.logs.String(); !strings.Contains(logged, `level=WARN msg="checks thread: the host configuration could not be read`) {
		t.Errorf("not warned:\n%s", logged)
	}
	if got := lab.checksThread("a look that cannot read the configuration"); got.ID != th.ID || !got.Open() {
		t.Errorf("the thread is %s, open %v; want %s, open", got.ID, got.Open(), th.ID)
	}
	if got := lab.checksRecord()[lab.root]; got != th.ID {
		t.Errorf("recorded %q, want %s", got, th.ID)
	}
}
